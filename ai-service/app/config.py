import os 
from dotenv import load_dotenv

load_dotenv()

class Settings:
    REDIS_ADDR: str= os.getenv("REDIS_ADDR", "localhost:6379")
    REDIS_QUEUE: str= os.getenv("REDIS_QUEUE", "orthovision:mri_tasks")
    MODEL_PATH: str= os.getenv("MODEL_PATH", "models/engine/scripts/final_solution.py")
    OUTPUT_DIR: str= os.getenv("OUTPUT_DIR", "storage/output")
    BACKEND_URL: str= os.getenv("BACKEND_URL", "http://localhost:8000")

settings = Settings()