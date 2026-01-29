# BE-ITINERARY-AI

Service AI untuk Itinerary Generator, bertugas memberikan rekomendasi dan menyusun rencana perjalanan cerdas menggunakan LLM (OpenRouter).

## 📋 Prasyarat (Prerequisites)

1. **Go** (v1.24 atau lebih baru)
2. **PostgreSQL** (Database utama)
3. **Redis** (Untuk caching session/response)
4. **OpenRouter API Key** (Untuk akses LLM)

## ⚙️ Instalasi & Konfigurasi

### 1. Clone Repository
```bash
git clone <repository-url>
cd BE-ITINERARY-AI
```

### 2. Install Dependencies
```bash
go mod tidy
```

### 3. Konfigurasi Environment Variables
Buat file `.env` baru di root folder (atau salin jika ada contoh). Berikut adalah variabel yang **wajib** diset:

```env
# Server Config
APP_NAME="Itinerary AI"
APP_URL=http://localhost:8080
SERVER_HOST=localhost
SERVER_PORT=8080
ENVIRONMENT=development

# Database Config (Biasanya sama dengan BE-ITINERARY utama)
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=password_anda
DB_NAME=itinerary_db
DB_SSLMODE=disable

# Redis Config
REDIS_HOST=localhost
REDIS_PORT=6380
REDIS_PASSWORD=

# OpenRouter AI Config (Wajib untuk fitur AI)
OPENROUTER_API_KEY=sk-or-v1-xxxxxxxxxxxxxxxx
OPENROUTER_BASE_URL=https://api.openrouter.ai/v1
OPENROUTER_MODEL_NAME=openai/gpt-4o-mini
OPENROUTER_TEMPERATURE=0.7

# Google Maps Platform (Wajib untuk Place Details & Photos)
GOOGLE_MAPS_API_KEY=AIzaSy...

# Unsplash API (Fallback Image Search)
UNSPLASH_ACCESS_KEY=...

# DigitalOcean Spaces / S3 (Penyimpanan Foto)
DO_SPACES_KEY=...
DO_SPACES_SECRET=...
DO_SPACES_ENDPOINT=https://sgp1.digitaloceanspaces.com
DO_SPACES_REGION=sgp1
DO_SPACES_BUCKET=your-bucket
DO_SPACES_PATH=places/
# DO_SPACES_CDN_URL=https://cdn.yourdomain.com (Opsional)

# Tuning (Opsional)
PLACE_CACHE_TTL_MINUTES=60
PLACE_DATA_FRESHNESS_HOURS=168
```

### 4. Setup Database
Service ini terhubung ke database `itinerary_db` yang sama dengan backend utama. Pastikan database tersebut sudah ada. Jika ada migrasi khusus untuk service AI ini, pastikan untuk menjalankannya (cek folder `internal/infrastructure/database` atau `migrations` jika ada).

Jika menggunakan GORM AutoMigrate di `main.go`, tabel akan dibuat otomatis saat aplikasi dijalankan.

## 🚀 Menjalankan Aplikasi

Jalankan perintah berikut:

```bash
go run main.go
```

Server akan berjalan di `http://localhost:4001` (atau port yang Anda set di `.env`).

## 🔗 Integrasi
Service ini biasanya dipanggil oleh **BE-ITINERARY** (Main Backend) atau frontend langsung untuk fitur-fitur spesifik AI.
