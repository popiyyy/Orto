# Roadmap Pengembangan OrthoVision AI (Knee Assist)

Dokumen ini berisi tahapan pengembangan **OrthoVision AI (Knee Assist)** secara menyeluruh, mulai dari persiapan infrastruktur, pembangunan layanan AI dan backend asinkron, hingga pengembangan antarmuka web dan *deployment*.

---

## Fase 1: Persiapan Infrastruktur, Database & Kontainerisasi
Tahap awal berfokus pada penyediaan fondasi penyimpanan data medis dan lingkungan eksekusi yang konsisten sebelum masuk ke penulisan kode fitur.

- [ ] **1. Konfigurasi Database & Autentikasi (Supabase / PostgreSQL)**
  - Membuat skema tabel relasional untuk menyimpan data pengguna (`dokter` dan `admin` beserta NIP/NIK/ID pegawai).
  - Menyimpan profil pasien (nama, jenis kelamin, nomor rekam medis, riwayat, diagnosa), data pemindaian MRI, status antrean, skor probabilitas model, tingkat triase, serta riwayat laporan klinis.
- [ ] **2. Konfigurasi Object Storage (AWS S3 / Supabase Storage)**
  - Menyiapkan *bucket* penyimpanan khusus untuk menampung file mentah DICOM (`.dcm`), arsip `.zip` berukuran besar, serta hasil gambar *heatmap* Grad-CAM.
  - Mengaktifkan kebijakan **CORS** dan akses **Presigned URL** agar unggahan dapat dilakukan langsung dari browser.
- [ ] **3. Setup Message Broker (Redis)**
  - Menyiapkan instance Redis sebagai pengelola antrean tugas (*task queue*) asinkron antara backend utama dan layanan inferensi AI.
- [ ] **4. Kontainerisasi Lingkungan (Docker & Docker Compose)**
  - Membungkus layanan Frontend (**Next.js**), API Gateway (**Go**), dan ML Inference Service (**Python**) ke dalam *container* terpisah agar tidak terjadi konflik dependensi saat perpindahan dari lingkungan lokal ke server cloud (**Vercel** dan **GCP/Dewacloud**).

---

## Fase 2: Pengembangan & Optimasi Pipeline AI (Python Service)
Layanan ini diisolasi menggunakan **Python (FastAPI)** dan dijalankan pada instance cloud ber-GPU (**NVIDIA CUDA**) untuk memproses gambar medis bervolume tinggi dalam hitungan detik.

- [ ] **1. Pipeline Preprocessing DICOM**
  - Menggunakan pustaka `pydicom` untuk membaca paket file DICOM, mengekstrak *raw pixel array* multi-irisan (*slices*), melakukan normalisasi intensitas cahaya (*Windowing*), dan mengubahnya menjadi matriks Tensor standar.
- [ ] **2. Model Deteksi Kelainan Lutut (2.5D CNN + ONNX)**
  - Menggunakan arsitektur **2.5D CNN** (seperti ResNeSt atau EfficientNet) yang dilatih dengan dataset RSNA MRI Lutut untuk menganalisis kedalaman beberapa *slice* sekaligus dan mengeluarkan skor probabilitas untuk 12 kelainan spesifik (robekan ACL/PCL, meniskus, osteoarthritis, dll.).
  - Mengonversi bobot model PyTorch ke format **ONNX Runtime** (atau TensorRT) guna memangkas latensi inferensi agar analisis selesai di bawah 60–90 detik.
- [ ] **3. Visualisasi Lokalisasi (Grad-CAM & Smart Slice Highlighting)**
  - Mengimplementasikan algoritma **Grad-CAM** untuk menelusuri piksel yang paling memengaruhi keputusan model dan menghasilkan gambar *heatmap* area cedera.
  - Memfilter 5–10 *slice* paling kritis agar dokter tidak perlu memeriksa ratusan gambar secara manual.
- [ ] **4. Otomatisasi Draf Laporan & Triase (VLM + RAG)**
  - Menghubungkan keluaran deteksi visual dengan **Vision-Language Model (VLM)** yang diperkaya oleh **Retrieval-Augmented Generation (RAG)** berbasis pedoman klinis ortopedi untuk menyusun draf narasi laporan medis otomatis.
  - Membuat logika pemetaan tingkat keparahan otomatis ke dalam kategori triase:
    - **Merah:** Gawat Darurat (misal: putus ligamen total).
    - **Kuning:** Gawat Tidak Darurat.
    - **Hijau:** Normal / Ringan.
- [ ] **5. Worker Antrean Redis**
  - Membuat *background worker* di FastAPI yang terus memantau *Job ID* dari Redis, mengunduh DICOM dari S3/Supabase Storage, menjalankan seluruh pipeline AI, menyimpan hasilnya ke PostgreSQL/Storage, lalu mengirim sinyal selesai ke Redis.

---

## Fase 3: Pengembangan API Gateway & Core Backend (Go Fiber)
Backend utama dibangun menggunakan **Go (Fiber)** dan **GORM** untuk menangani konkurensi tinggi, keamanan akses, dan komunikasi *real-time*.

- [ ] **1. Manajemen Autentikasi & Profil Pengguna**
  - Membangun endpoint *Login*, otorisasi berbasis peran (*Dokter* vs *Admin*), pembaruan profil (foto, nama, NIP/NIK/ID Pegawai), dan fitur ganti kata sandi.
- [ ] **2. Manajemen Data Pasien & Riwayat Medis**
  - Membuat API CRUD untuk daftar pasien (Nama, Jenis Kelamin, No. Rekam Medis, Riwayat Penyakit, Diagnosa) serta riwayat pemindaian MRI lampau (*History MRI*).
  - Menyediakan endpoint agregasi skor klinis dari waktu ke waktu untuk menyuplai data komponen **Spider Chart** dan ringkasan perkembangan pasien.
- [ ] **3. Orkestrasi Upload & Antrean Asinkron**
  - Membuat endpoint penghasil **Presigned URL** sehingga frontend dapat mengunggah file MRI langsung ke AWS S3/Supabase Storage tanpa membebani memori server Go.
  - Setelah unggahan selesai, Go menyimpan metadata pemindaian dengan status awal `Menunggu` di database dan mendorong ID tugas ke antrean Redis.
- [ ] **4. Komunikasi Real-Time (WebSocket)**
  - Mengimplementasikan server WebSocket di Go Fiber untuk meneruskan pembaruan status analisis secara seketika (`Menunggu` → `Diproses` → `Selesai`) ke layar dokter tanpa perlu memuat ulang halaman.

---

## Fase 4: Pengembangan Antarmuka Web & Medical Viewer (Next.js)
Antarmuka klien dibangun menggunakan **Next.js (TypeScript)**, **Tailwind CSS**, dan **shadcn/ui** dengan fokus pada kecepatan alur kerja klinis.

- [ ] **1. Layout Utama, Autentikasi & Pengaturan Akun**
  - Membangun halaman *Login*, *Navbar* navigasi utama, serta halaman *Profile & Settings* untuk pengelolaan identitas dokter/admin dan penggantian kata sandi.
- [ ] **2. Dashboard Utama & Sistem Triase**
  - Menampilkan kartu statistik ringkasan jumlah pasien berdasarkan kategori triase (**Merah**, **Kuning**, **Hijau**) dan indikator **Status Analisis** (*Selesai*, *Diproses*, *Menunggu*) yang terhubung ke WebSocket.
  - Menyajikan daftar kerja (*worklist*) pasien yang otomatis memprioritaskan kasus triase **Merah** di urutan teratas.
- [ ] **3. Halaman Daftar & Detail Perkembangan Pasien**
  - Menampilkan tabel pasien lengkap dengan pencarian dan filter rekam medis.
  - Pada halaman detail pasien, menampilkan tab *History MRI* lampau, *Summary* perkembangan klinis, serta visualisasi **Spider Chart** untuk membandingkan tingkat keparahan/pemulihan berbagai parameter lutut pasien.
- [ ] **4. Modul Unggah & Cornerstone 3D DICOM Viewer**
  - Membuat antarmuka *drag-and-drop* unggah MRI yang terhubung ke *Presigned URL* S3/Supabase.
  - Mengintegrasikan pustaka **Cornerstone.js / Cornerstone 3D** untuk merender irisan gambar DICOM langsung di browser, dilengkapi alat pengatur kontras (*Window/Level*), navigasi *slice*, dan tombol *toggle* untuk menumpangkan (*overlay*) lapisan **Grad-CAM** serta skor klasifikasi model AI.
- [ ] **5. Validasi Laporan (Human-in-the-Loop) & Ekspor PDF**
  - Menyediakan panel berdampingan antara *viewer* MRI dan draf laporan hasil VLM/RAG agar dokter dapat meninjau, menyunting teks laporan, dan menekan tombol **"Approve"**.
  - Saat disetujui, sistem otomatis memperbarui *Summary Perkembangan Pasien* dan menyediakan fitur unduh dokumen **PDF** yang berisi laporan resmi dokter beserta tangkapan gambar hasil klasifikasi AI.

---

## Fase 5: Integrasi End-to-End, Deployment & Simulasi Demo
Tahap akhir memastikan seluruh layanan berjalan mulus secara daring dan siap didemonstrasikan di hadapan juri.

- [ ] **1. Pengujian Alur Penuh (End-to-End)**
  - Menguji skenario lengkap mulai dari dokter login, mengunggah file DICOM pasien baru, memantau perubahan status *real-time* via WebSocket, memeriksa sorotan Grad-CAM di Cornerstone 3D, menyetujui draf laporan, hingga mengunduh hasil PDF.
- [ ] **2. Deployment ke Cloud**
  - Melakukan *deploy* aplikasi Next.js ke **Vercel**, layanan Go Backend ke **GCP** (Cloud Run/Compute Engine), dan *worker* Python ML ke instance GPU Cloud (**GCP** atau **Dewacloud**).
- [ ] **3. Persiapan Skenario Pitching**
  - Menyiapkan satu studi kasus pasien cedera lutut akut (**Triase Merah**) untuk didemokan secara langsung, menonjolkan efisiensi waktu dari unggah hingga keputusan tindakan medis serta tombol persetujuan rencana perawatan pasien.