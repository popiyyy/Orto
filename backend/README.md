# OrthoVision AI Backend

Layanan Core Backend API berbasis **Go (Fiber)** dan **GORM** untuk mengorkestrasi antrean inferensi AI, autentikasi pengguna, data rekam medis pasien, serta komunikasi *real-time* via WebSocket.

## Struktur Direktori
```
backend/
├── cmd/
│   └── server/
│       └── main.go           # Entry point aplikasi
├── internal/
│   ├── config/              # Konfigurasi environment (PORT, DB, Redis, S3)
│   ├── database/            # Setup GORM & AutoMigrate skema tabel
│   ├── models/              # Model data: User, Patient, MRIScan (Triase & Status)
│   ├── services/            # Redis task queue & WebSocket real-time Hub
│   ├── handlers/            # HTTP controller / handler API
│   └── routes/              # Routing endpoint API v1 & WebSocket
├── go.mod
└── README.md
```

## Menjalankan Backend Secara Lokal
```bash
cd backend
go run cmd/server/main.go
```

## Menjalankan Docker 
``` bash 
# Salin konfigurasi environment jika diperlukan kustomisasi
cp .env.example .env                                         

# Jalankan seluruh stack (Postgres, Redis, Go Backend)               
docker compose up -d --build
```
