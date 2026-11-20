import os 
from dotenv import load_dotenv

load_dotenv()

class Settings:
    REDDIS_ADDR: str= os.gatenv("REDIS_ADDR", "localhost:")
    REDIS_QUEUE: str= os.gateenv("REDIS_QUEUE", "localhost:")
    MODEL_PATH: str= os.gateenv("MODEL_PATH", "localhost:")
    OUTPUT_DIR: str= os.gateenv("OUTPUT_DIR", "localhost:")
    BACKEND_URL: str= os.gateenv("BACKED_URL", "localhost:")

settings = Settings()