# Asset Management System

Aplikasi fullstack untuk manajemen aset perusahaan. Mendukung pengelolaan aset, kategori, lokasi, dan peminjaman aset dengan fitur upload file ke object storage.

## Tech Stack

### Backend
- **Language:** Go 1.24
- **Framework:** Gin
- **ORM:** GORM
- **Database:** PostgreSQL 16
- **Architecture:** Clean Architecture (Domain, Repository, Usecase, Handler)

### Frontend
- **Framework:** Vue 3 (Composition API)
- **CSS Framework:** Tailwind CSS 4
- **HTTP Client:** Axios (dengan interceptor)
- **State Management:** Pinia
- **Charts:** Chart.js + vue-chartjs

### Infrastructure
- **File Storage:** MinIO (S3-compatible)
- **Queue Worker:** Redis
- **Containerization:** Docker + Docker Compose
- **Web Server:** Nginx (production)

## Arsitektur

```
backend/
├── cmd/main.go                  # Entry point
├── migrations/                  # SQL migration files (golang-migrate)
└── internal/
    ├── domain/                  # Models, request/response DTOs, interfaces
    ├── repository/              # Database access (implements domain interfaces)
    ├── infrastructure/          # External services: MinIO storage, Redis queue
    ├── usecase/                 # Business logic (depends only on domain interfaces)
    ├── handler/                 # HTTP handlers + routing
    ├── middleware/               # Auth (JWT) & CORS middleware
    ├── worker/                  # Background job processor
    └── config/                  # Configuration, DB connection, migrations

frontend/
├── src/
│   ├── views/                   # Page components
│   ├── components/              # Reusable components (DataTable, Modal, dll)
│   ├── composables/             # Axios client + interceptors
│   ├── stores/                  # Pinia auth store
│   └── router/                  # Vue Router + auth guards
├── nginx.conf                   # Production config
└── Dockerfile
```

## Cara Menjalankan

### Prasyarat
- Docker & Docker Compose

### Langkah

```bash
# Clone repository
git clone <repository-url>
cd asset-management

# Jalankan semua service
docker-compose up --build

# Atau jalankan di background
docker-compose up --build -d
```

Aplikasi akan tersedia di:
- **Frontend:** http://localhost:3000
- **Backend API:** http://localhost:8080
- **MinIO Console:** http://localhost:9001

### Default Login
- **Email:** admin@admin.com
- **Password:** password123

## API Endpoints

### Auth (Public)
| Method | Endpoint | Deskripsi |
|--------|----------|-----------|
| POST | `/api/auth/register` | Registrasi user baru |
| POST | `/api/auth/login` | Login (mengembalikan JWT token) |

### Auth (Protected)
| Method | Endpoint | Deskripsi |
|--------|----------|-----------|
| GET | `/api/auth/profile` | Profil user yang sedang login |

### Categories
| Method | Endpoint | Deskripsi |
|--------|----------|-----------|
| GET | `/api/categories` | List semua kategori (pagination + search) |
| POST | `/api/categories` | Buat kategori baru |
| GET | `/api/categories/:id` | Detail kategori |
| PUT | `/api/categories/:id` | Update kategori |
| DELETE | `/api/categories/:id` | Hapus kategori |

### Locations
| Method | Endpoint | Deskripsi |
|--------|----------|-----------|
| GET | `/api/locations` | List semua lokasi (pagination + search) |
| POST | `/api/locations` | Buat lokasi baru |
| GET | `/api/locations/:id` | Detail lokasi |
| PUT | `/api/locations/:id` | Update lokasi |
| DELETE | `/api/locations/:id` | Hapus lokasi |

### Assets
| Method | Endpoint | Deskripsi |
|--------|----------|-----------|
| GET | `/api/assets` | List aset (pagination, search, filter) |
| POST | `/api/assets` | Buat aset baru |
| GET | `/api/assets/stats` | Statistik aset (dashboard) |
| GET | `/api/assets/:id` | Detail aset |
| PUT | `/api/assets/:id` | Update aset |
| DELETE | `/api/assets/:id` | Hapus aset |
| POST | `/api/assets/:id/upload` | Upload file (image/document) via queue |
| GET | `/api/assets/:id/file` | Get presigned URL file |

### Loans
| Method | Endpoint | Deskripsi |
|--------|----------|-----------|
| GET | `/api/loans` | List semua peminjaman |
| POST | `/api/loans` | Buat peminjaman baru |
| PUT | `/api/loans/:id/return` | Kembalikan aset |

## Dokumentasi API

Import file `Asset_Management_API.postman_collection.json` ke Postman untuk dokumentasi lengkap dengan contoh request/response.

## Fitur

- Login & registrasi administrator (JWT)
- CRUD kategori, lokasi, dan aset
- Peminjaman & pengembalian aset
- Upload gambar & dokumen (diproses async via Redis queue, disimpan di MinIO)
- Dashboard dengan statistik & chart
- Pencarian dan filter data
- Pagination di semua list
- Validasi input di semua endpoint
- Reusable components (DataTable, Modal, FileUploader, StatusBadge, Pagination)
- Database migration menggunakan golang-migrate
