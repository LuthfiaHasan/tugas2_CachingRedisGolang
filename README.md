# Redis Caching dengan Golang 🚀

Project demo untuk belajar Redis caching di Golang menggunakan pola **Cache-Aside**.

---

## 📦 Struktur Project

```
tugas2/
├── main.go               ← Entry point, demo semua fitur
├── cache/
│   └── redis.go          ← Wrapper Redis client
├── model/
│   └── user.go           ← Struct User
├── repository/
│   └── user_repo.go      ← Logic caching (Cache-Aside pattern)
└── README.md
```

---

## 🛠️ Prerequisites

### 1. Install Go
Download dari: https://go.dev/dl/

### 2. Install & Jalankan Redis

**Option A: Docker (paling mudah)**
```bash
docker run -d -p 6379:6379 --name redis-demo redis
```

**Option B: Windows (Memurai)**
Download dari: https://www.memurai.com/

**Option C: WSL (Windows Subsystem for Linux)**
```bash
sudo apt update && sudo apt install redis-server
sudo service redis-server start
```

---

## ▶️ Cara Menjalankan

```bash
# 1. Install dependencies
go mod tidy

# 2. Jalankan program
go run main.go
```

---

## 📚 Konsep yang Dipelajari

### 1. Cache-Aside Pattern
Pola paling umum digunakan. Alurnya:
```
[Baca]
  → Cek Redis dulu
  → Cache HIT?  → Kembalikan data dari Redis (cepat!)
  → Cache MISS? → Ambil dari DB → Simpan ke Redis → Kembalikan data

[Tulis]
  → Simpan ke DB
  → Hapus cache lama (cache invalidation)
```

### 2. TTL (Time To Live)
Setiap data di cache punya "masa berlaku". Setelah habis, Redis otomatis menghapusnya.
Ini mencegah data cache menjadi terlalu lama/basi (stale).

### 3. Cache Invalidation
Saat data di database berubah, cache yang lama harus dihapus.
Ini memastikan user selalu mendapat data terbaru.

---

## 🔑 Fungsi Redis yang Digunakan

| Fungsi | Kegunaan |
|--------|----------|
| `SET key value [EX seconds]` | Simpan data dengan/tanpa TTL |
| `GET key` | Ambil data |
| `DEL key` | Hapus data |
| `EXISTS key` | Cek apakah key ada |
| `TTL key` | Cek sisa waktu hidup data |
| `FLUSHALL` | Hapus semua data (hati-hati!) |

---

## 📋 Contoh Output Program

```
╔══════════════════════════════════════════╗
║   DEMO: Redis Caching dengan Golang      ║
╚══════════════════════════════════════════╝

========================================
  BAGIAN 3: Cache-Aside Pattern
========================================

[Percobaan 1] Ambil user ID=1 (pertama kali)
  [CACHE MISS] Key 'user:1' tidak ada di Redis, ambil dari database...
  [CACHE SET]  Data user 1 disimpan ke Redis (TTL: 30s)
✓ Data diterima: {ID:1 Name:Budi Santoso ...}

[Percobaan 2] Ambil user ID=1 lagi
  [CACHE HIT]  Key 'user:1' ditemukan di Redis
✓ Data diterima: {ID:1 Name:Budi Santoso ...}
```
