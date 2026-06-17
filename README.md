# 🧺 Arrow Laundry Management

Aplikasi manajemen laundry berbasis web dengan fitur pendaftaran laundry, pengelolaan layanan, dan autentikasi pengguna.

## 🛠️ Tech Stack

| Bagian | Teknologi |
|--------|-----------|
| **Frontend** | Vue 3, Vite, Pinia, Vue Router, Axios |
| **Backend** | Go (Golang), Gin Framework, GORM |
| **Database** | PostgreSQL (Supabase) |
| **Auth** | JWT (JSON Web Token) |

## 📁 Struktur Proyek

```
Arrow/
├── backend/          # REST API dengan Go + Gin
│   ├── config/       # Koneksi database
│   ├── controllers/  # Logic handler API
│   ├── middleware/   # JWT Auth middleware
│   ├── models/       # Model database (User, Laundry, Service)
│   ├── routes/       # Definisi rute API
│   └── main.go
└── frontend/         # UI dengan Vue 3 + Vite
    └── src/
        ├── views/    # Halaman (Home, Login, Register, Admin)
        ├── stores/   # State management (Pinia)
        ├── router/   # Vue Router
        └── api/      # Axios API calls
```

## 🚀 Cara Menjalankan

### Backend

1. Masuk ke folder backend dan buat file `.env`:
   ```env
   PORT=3000
   DB_DSN=your_postgresql_connection_string
   JWT_SECRET=your_secret_key
   ```

2. Jalankan server:
   ```bash
   cd backend
   go run main.go
   ```

   Server berjalan di `http://localhost:3000`

### Frontend

```bash
cd frontend
npm install
npm run dev
```

Frontend berjalan di `http://localhost:5173`

## 📡 API Endpoints

### Public (Tanpa Autentikasi)

| Method | Endpoint | Deskripsi |
|--------|----------|-----------|
| `POST` | `/api/auth/register` | Daftar akun baru |
| `POST` | `/api/auth/login` | Login & dapatkan JWT |
| `GET` | `/api/laundries` | Lihat semua laundry |
| `GET` | `/api/laundries/:id/services` | Lihat layanan suatu laundry |

### Protected (Butuh JWT Token)

| Method | Endpoint | Deskripsi |
|--------|----------|-----------|
| `POST` | `/api/laundries` | Tambah laundry |
| `PUT` | `/api/laundries/:id` | Update laundry |
| `DELETE` | `/api/laundries/:id` | Hapus laundry |
| `POST` | `/api/services` | Tambah layanan |
| `DELETE` | `/api/services/:id` | Hapus layanan |

## 📄 Halaman Frontend

- **`/`** — Halaman utama (daftar laundry & layanan)
- **`/login`** — Login pengguna
- **`/register`** — Registrasi akun
- **`/admin/laundry`** — Kelola data laundry *(admin)*
- **`/admin/service`** — Kelola layanan laundry *(admin)*

## 📦 Prasyarat

- **Go** 1.21+
- **Node.js** 18+
- Akses ke database **PostgreSQL**
