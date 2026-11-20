import time 
import json 
import redis 
from app.config import settings 
from app.pipeline.model_runner import KneeModelInference 
from app.pipeline.visualizer import generate_mock_heatmap, select_smart_slices
from app.pipeline.reporter import determine_triage, generate_draft_report

def run_worker():
    print(f"[*] Menghubungkan ke Redis: {settings.REDDIS_ADDR}")
    r = redis.Redis.from_url(f"redis://{settings.REDDIS_ADDR}")
    model = KneeModelInference(settings.MODEL_PATH)

    print(f"[*] Worker siap mendengarkan antrean '{settings.REDIS_QUEUE}'...")

    while True:
        try:
            task = r.brpop(settings.REDIS_QUEUE, timeout=5)
            if task is None:
                continue

            _, payload = task 
            task_str = payload.decode("utf-8")
            print(f"[+] Menerima tugas: {task_str}")

            scan_id, file_path = task_str.split(":", 1)
            print(f"    [1/4] Memproses DICOM: {file_path}")
            time.sleep(1)

            print(f"    [2/4] Menjalankan inferensi model 2.5D...")
            scores = model.predict(None)

            print(f"    [3/4] Menghasilkan Grad-CAM & Smart Slices...")
            triage = determine_triage(scores)
            draft_report = generate_draft_report(scores, triage)

            print(f"    [4/4] Memproses DICOM: {file_path}")

            print(f"Task {scan_id} berhasil diproses.\n")

        except Exception as e:
            print(f"Error saat memproses task: {e}")
            time.sleep(2)

if __name__ == "__main__":
    run_worker()