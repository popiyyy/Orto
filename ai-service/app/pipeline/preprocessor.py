import numpy as np 
import pydicom 
from typing import List, Tuple

# Membaca List File Dicom dan urutkan berdasarkan SliceLocation  
def read_and_sort_dicom(files: List[str]) -> List[pydicom.dataset.FileDataset]: 
    slices = [pydicom.dcmread(f) for f in files]
    slices.sort(key=lambda s: float(getattr(s, "SliceLocation", 0 )))
    return slices

# Normalisasi Nilai Hounsfield Unit (HU)
def apply_windowing(pixel_array: np.ndarray, window_center: float = 400.0, window_width: float = 1000.0) -> np.ndarray:
    img_min = window_center - window_width // 2
    img_max = window_center + window_width // 2 
    windowed = np.clip(pixel_array, img_min, img_max)
    normalized = (windowed - img_min) / (img_max - img_min)
    return (normalized * 255.0).astype(np.uint8)

""""  
    Mengubah irisan DICOM berurutan menjadi stack 2.5D (N x 3 x H x W).
    Setiap channel i berisi [slice_{t-1}, slice_t, slice_{t+1}].
"""
def prepare_25d_tensor(slices: List[pydicom.dataset.FileDataset]) -> np.ndarray:
    processed_slices = [apply_windowing(s.pixel_array) for s in slices]
    num_slices = len(processed_slices)

    stacks = []
    for i in range(num_slices):
        prev_idx = max()
        next_idx = min()
        stack = np.stack([
            processed_slices[prev_idx], 
            processed_slices[i],
            processed_slices[next_idx]
        ], axis=0) # 3 x H x W

    return np.array(stacks, dtype=np.float32) / 255.0