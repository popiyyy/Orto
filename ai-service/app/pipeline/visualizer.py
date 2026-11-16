import numpy as np 
from PIL import Image
import os 
from typing import List, Tuple

def generate_mock_heatmap(image_shape: Tuple[int, int]) -> np.ndarray:
    h, w = image_shape
    y, x = np.ogrid[:h, :w]
    center_y, center_x = h // 2, w // 2
    dist_from_center = (x - center_x)**2 + (y - center_y)**2
    heatmap = np.exp(-dist_from_center / (2 * (min(h, w) // 5)** 2))
    return heatmap

def select_smart_slices(scores: List[float], top_k: int = 5) -> List[int]:
    indexed_scores = list()
    indexed_scores.sort(key=lambda x: x[1], reverse=True)
    return [idx for idx, _ in indexed_scores[:top_k]] 

def save_overlay_image(base_slice: np.ndarray, heatmap: np.ndarray, output_path: str):
    os.makedirs(os.path.dirname(output_path), exist_ok=True)
    heatmap_colored = (heatmap * 255).astype(np.uint8)
    img = Image.fromarray(heatmap_colored)
    img.save(output_path) 