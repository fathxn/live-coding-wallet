## persyaratan
untuk menjalankan ini, pastikan anda telah menginstal:
- **Go** (versi 1.25 atau lebih baru)
- **PostgreSQL** (pastikan server database menyala)

---

## langkah-langkah menjalankan proyek

### 1. Duplikasi & Konfigurasi Environment File
ubah file konfigurasi `.env.example` menjadi `.env` di root direktori proyek anda:

buka file `.env` baru tersebut, lalu sesuaikan konfigurasi koneksi database PostgreSQL Aandanda:

```env
SERVICE_NAME=wallet-trx
SERVICE_PORT=8000
SERVICE_TIMEOUT=5s

DATABASE_HOST=127.0.0.1
DATABASE_PORT=5432
DATABASE_NAME=live-coding
DATABASE_USER=postgres
DATABASE_PASSWORD=your_password_here
```

### 2. inisialisasi/migrasi database
proyek ini menyediakan dua mekanisme migrasi:

* **Otomatis (GORM Auto-Migrate)**: Ketika Anda menjalankan server Go, GORM akan secara otomatis membuat dan menyinkronkan tabel `wallets` dan `transactions` beserta indeksnya di database Anda.
* **Manual (SQL Migrations)**: File DDL mentah tersedia di folder `migrations/`:
  - `migrations/000001_init_schema.up.sql` (untuk membuat tabel & constraints)
  - `migrations/000001_init_schema.down.sql` (untuk mereset tabel)

### 3. Jalankan Aplikasi Server
Gunakan perintah berikut di root folder proyek untuk mengunduh modul dependensi (jika diperlukan) dan menjalankan HTTP server:

```bash
# Mengunduh modul dependensi
go mod download

# Menjalankan HTTP server
go run ./cmd/server
```

Server Anda akan berjalan secara default pada port `8000` (atau port yang didefinisikan pada `.env` Anda).

---

## Cara Pengujian API (Postman & cURL)

Telah disediakan file **[wallet_api_postman_collection.json](./wallet_api_postman_collection.json)** di root folder ini. Anda dapat mengimpornya langsung ke aplikasi Postman untuk pengujian cepat.

### Ringkasan Endpoint

#### 1. Create Wallet
* **Method**: `POST`
* **URL**: `http://localhost:8000/wallets`
* **Body (JSON)**:
  ```json
  {
    "user_id": "user_001",
    "currency": "USDT"
  }
  ```

#### 2. Get Balance
* **Method**: `GET`
* **URL**: `http://localhost:8000/wallets/:wallet_id/balance`

#### 3. Deposit
* **Method**: `POST`
* **URL**: `http://localhost:8000/wallets/:wallet_id/deposit`
* **Body (JSON)**:
  ```json
  {
    "amount": 100000,
    "reference_id": "deposit_ref_001"
  }
  ```

#### 4. Withdraw
* **Method**: `POST`
* **URL**: `http://localhost:8000/wallets/:wallet_id/withdraw`
* **Body (JSON)**:
  ```json
  {
    "amount": 50000,
    "reference_id": "withdraw_ref_001"
  }
  ```

#### 5. Transaction History
* **Method**: `GET`
* **URL**: `http://localhost:8000/wallets/:wallet_id/transactions?page=1&limit=10`
