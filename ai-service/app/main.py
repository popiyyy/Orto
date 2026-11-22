import base64
import subprocess 
import sys 
import tempfile
from pathlib import Path

import cv2
import numpy as np 
import pandas as pd 
import pydicom 
from fastapi import FastAPI, File, HTTPException, UploadFile

app = FastAPI(title="OrthoVision AI - CoAtNet - 384 Inference Service")

ENGINE_SCRIPT = Path("/models/scripts/engine/").resolve()
MODEL_PACKAGE = Path("/models/package/").resolve()

def determine_triage(predictions: dict[str, float]) -> str:
    if not predictions:
        return "Hijau (Normal / Ringan)"
    max_prob = max(predictions.values())
    urgent_keys = [k for k in predictions if "acl" in k.lower() or "pcl" in k.lower()]
    urgent_prob = max([predictions[k] for k in urgent_keys], default=0.0)

    if urgent_prob >= 0.75 or max_prob >= 0.80:
        return "Merah (Gawat Darurat)"
    elif max_prob >= 0.45:
        return "Kuning (Gawat Tidak Darurat)"
    return "Hijau (Normal / Ringan)"

def extract_preview_base64(dcm_bytes: bytes) -> str:
    ds = pydicom.dcmread(pydicom.filebase.DicomBytesIO(dcm_bytes))
    arr = ds.pixel_array.astype(np.float32)
    p_min, p_max = np.min(arr), np.max(arr)
    if p_max > p_min:
        arr = (arr - p_min) / (p_max - p_min) * 255.0
    img_u8 = cv2.resize(arr.astype(np.uint8), (384, 384))
    _, buf = cv2.imencode(".png", img_u8)
    return base64.b64encode(buf).decode("utf-8")

@app.get("/health")
def health_check():
    return {
        "status": "ready",
        "model": "CoAtNet-rMLP-2 384 (Mix5 SWA)",
        "package_exists": MODEL_PACKAGE.exists(),
    }

@app.post("/api/predict")
async def predict(files: list[UploadFile] = File(...)):
    if not files:
        raise HTTPException(status_code=400, detail="Minimal 1 file .dcm wajib diunggah")

    with tempfile.TemporaryDirectory() as tmpdir:
        data_dir = Path(tmpdir) / "data"
        series_root = data_dir / "test_series"
        series_root.mkdir(parents=True, exist_ok=True)

        study_id = "STUDY_001"
        series_meta = {}
        middle_dcm_bytes = None

        # 1. Kelompokkan file .dcm berdasarkan metadata DICOM
        for idx, f in enumerate(files):
            raw = await f.read()
            if idx == len(files) // 2:
                middle_dcm_bytes = raw

            ds = pydicom.dcmread(
                pydicom.filebase.DicomBytesIO(raw), stop_before_pixels=True
            )
            study_id = str(getattr(ds, "StudyInstanceUID", study_id))
            series_id = str(getattr(ds, "SeriesInstanceUID", f"SERIES_{idx}"))
            series_desc = str(getattr(ds, "SeriesDescription", "SAG_PD_FS"))

            target_dir = series_root / study_id / series_id
            target_dir.mkdir(parents=True, exist_ok=True)
            (target_dir / f"{idx:04d}.dcm").write_bytes(raw)

            series_meta[series_id] = {
                "study_id": study_id,
                "series_id": series_id,
                "series_description": series_desc,
            }

        # 2. Susun test.csv & test_series.csv sesuai standar pipeline ShuzhiLiu
        pd.DataFrame([{"study_id": study_id}]).to_csv(data_dir / "test.csv", index=False)
        pd.DataFrame(list(series_meta.values())).to_csv(
            data_dir / "test_series.csv", index=False
        )

        output_csv = Path(tmpdir) / "predictions.csv"

        # 3. Eksekusi inferensi CoAtNet-384 dalam mode fp16
        cmd = [
            sys.executable,
            str(ENGINE_SCRIPT),
            "predict",
            "--packages",
            str(MODEL_PACKAGE),
            "--data",
            str(data_dir),
            "--output",
            str(output_csv),
            "--precision",
            "fp16",
        ]
        proc = subprocess.run(cmd, capture_output=True, text=True)
        if proc.returncode != 0 or not output_csv.exists():
            raise HTTPException(
                status_code=500,
                detail=f"Inferensi CoAtNet gagal: {proc.stderr[-600:]}",
            )

        # 4. Parsing probabilitas 12 kelainan dari hasil prediksi
        df_pred = pd.read_csv(output_csv)
        row = df_pred.iloc[0].to_dict()
        predictions = {
            k: round(float(v), 4)
            for k, v in row.items()
            if k != "study_id" and isinstance(v, (int, float))
        }

        triase = determine_triage(predictions)
        top_findings = [
            f"{k.replace('_', ' ').title()} ({v * 100:.1f}%)"
            for k, v in sorted(predictions.items(), key=lambda x: x[1], reverse=True)
            if v >= 0.45
        ]
        draft_report = (
            f"Analisis CoAtNet-384 mendeteksi indikasi kelainan: {', '.join(top_findings)}."
            if top_findings
            else "Tidak ditemukan indikasi kelainan signifikan pada seri MRI lutut yang diperiksa."
        )

        preview_b64 = (
            extract_preview_base64(middle_dcm_bytes) if middle_dcm_bytes else ""
        )

        return {
            "triase": triase,
            "predictions": predictions,
            "draft_report": draft_report,
            "gradcam_image_base64": preview_b64,
        }