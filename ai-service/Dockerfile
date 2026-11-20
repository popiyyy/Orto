FROM python:3.11-slim

# Set environment variables                                                                                                                                       
    ENV PYTHONDONTWRITEBYTECODE=1 \                                                                                                                                   
        PYTHONUNBUFFERED=1 \                                                                                                                                          
        DEBIAN_FRONTEND=noninteractive

    WORKDIR /app

    # Install system dependencies yang dibutuhkan oleh OpenCV/Pillow/ONNX                                                                                             
    RUN apt-get update && apt-get install -y --no-install-recommends \                                                                                                
        build-essential \                                                                                                                                             
        curl \                                                                                                                                                        
        libgl1 \                                                                                                                                                      
        libglib2.0-0 \                                                                                                                                                
        && rm -rf /var/lib/apt/lists/*

    # Copy requirements dan install dependensi Python                                                                                                                 
    COPY requirements.txt .                                                                                                                                           
    RUN pip install --no-cache-dir --upgrade pip && \                                                                                                                 
        pip install --no-cache-dir -r requirements.txt  
        
    # Copy seluruh source code                                                                                                                                        
    COPY . .

    # Expose port untuk FastAPI (jika menjalankan server API AI)                                                                                                      
    EXPOSE 8000                                                                                                                                                       

    # Default command: jalankan FastAPI server                                                                                                                        
    # (Atau ubah ke ["python", "-m", "app.worker"] jika khusus dijadikan Redis worker)                                                                                
    CMD ["uvicorn", "app.main:app", "--host", "0.0.0.0", "--port", "8000"]