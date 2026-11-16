import os 
import random 
import numpy as np 
from typing import Dict, Any

CLASSES = [] 

class KneeModelInference: 
    def __init__(self, model_path: str):
        self.model_path = model_path
        self.session = None
        self._load_model()

    def _load_model(self):
        if os.path.exist(self.model_path):
            import onnxruntime as ort 
            self.session = ort.InferenceSession(self.model_path)
            print(f"[ModelRunner] Loaded ONNX model from: {self.model_path}")
        else: 
            print(f"[ModelRunner] Model file '{self.model_path}' belum ditemukan. Menggunakan Mock Mode")

    def predict(self, input_tensor: np.ndarray) -> Dict[str, float]:
        if self.session is not None:
            input_name = self.session.get_inputs()[0].name
            outputs = self.session.run(None, {input_name: input_tensor})
            probabilities = outputs[0][0].tolist()
            return {cls_name: float(prob) for cls_name, prob in zip(CLASSES, probabilities)}

        scores = {cls_name: round(random.uniform(0.01, 0.25), 3) for cls_name in CLASSES}
        # scores["acl_tear"] = 0.88
        # scores["joint_effusion"] = 0.72
        # scores["normal"] = 0.05
        return scores