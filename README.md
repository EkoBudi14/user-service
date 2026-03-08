# ⚽ User Service — Mini Soccer Booking

Backend service untuk manajemen user dan autentikasi pada aplikasi booking lapangan futsal/mini soccer. Dibangun menggunakan **Go** dengan arsitektur clean architecture.

## 🛠 Tech Stack

| Kategori             | Teknologi                               |
| -------------------- | --------------------------------------- |
| **Language**         | Go 1.25                                 |
| **Framework**        | [Gin](https://github.com/gin-gonic/gin) |
| **ORM**              | [GORM](https://gorm.io/)                |
| **Database**         | PostgreSQL 15                           |
| **Authentication**   | JWT (HS256) + API Key (SHA-256)         |
| **Config**           | Viper + Consul (remote config)          |
| **Containerization** | Docker + Docker Compose                 |
| **CI/CD**            | Jenkins                                 |

## 📁 Project Structure

```
user-service/
├── cmd/                # Application entrypoint (cobra command)
├── common/             # Shared utilities & response helpers
│   ├── response/       # Standard API response format
│   └── util/           # Config binding (JSON & Consul)
├── config/             # App & database configuration
├── constants/          # Constant values & error definitions
├── controllers/        # HTTP request handlers
│   └── user/           # User controller
├── database/           # Database connection & seeders
│   └── seeders/        # Data seeders (roles, etc.)
├── domain/
│   ├── dto/            # Data Transfer Objects (request/response)
│   └── models/         # GORM models (User, Role)
├── middlewares/        # Gin middlewares (auth, rate limiter, panic handler)
├── repositories/       # Data access layer
│   └── user/           # User repository
├── routes/             # Route registration
│   └── user/           # User routes
├── services/           # Business logic layer
│   └── user/           # User service
├── config.json         # Local configuration file
├── docker-compose.yml  # Docker Compose setup
├── Dockerfile          # Multi-stage Docker build
├── Jenkinsfile         # CI/CD pipeline
└── Makefile            # Build & deployment shortcuts
```

## 🔗 API Endpoints

Base URL: `/api/v1/auth`

| Method | Endpoint    | Auth | Deskripsi                               |
| ------ | ----------- | ---- | --------------------------------------- |
| `POST` | `/register` | ❌   | Registrasi user baru                    |
| `POST` | `/login`    | ❌   | Login dan mendapatkan JWT token         |
| `GET`  | `/user`     | ✅   | Mendapatkan data user yang sedang login |
| `GET`  | `/:uuid`    | ✅   | Mendapatkan data user berdasarkan UUID  |
| `PUT`  | `/:uuid`    | ✅   | Update data user berdasarkan UUID       |

> **Catatan:** Endpoint yang membutuhkan auth (✅) memerlukan **Bearer Token** (JWT) dan **API Key** di header request.

## ⚡ Quick Start

### Prerequisites

- [Go](https://golang.org/dl/) 1.25+
- [Docker](https://www.docker.com/) & Docker Compose
- [Git](https://git-scm.com/)

### 1. Clone Repository

```bash
git clone https://github.com/Mini-Soccer-Project/user-service.git
cd user-service
```

### 2. Setup Environment

```bash
cp .env.example .env
```

Isi file `.env` sesuai kebutuhan:

```env
TIMEZONE=Asia/Jakarta
CONSUL_HTTP_URL=          # URL Consul (opsional, untuk remote config)
CONSUL_HTTP_KEY=          # Key path di Consul
CONSUL_HTTP_TOKEN=        # Consul access token
CONSUL_WATCH_INTERVAL_SECONDS=60
```

### 3. Konfigurasi Aplikasi

Edit `config.json` untuk konfigurasi lokal:

```json
{
  "port": 8001,
  "appName": "user-service",
  "appEnv": "local",
  "signatureKey": "your-signature-key",
  "database": {
    "host": "postgres",
    "port": 5432,
    "name": "",
    "username": "",
    "password": "",
    "maxOpenConnections": 10,
    "maxLifeTimeConnection": 10,
    "maxIdleConnections": 10,
    "maxIdleTime": 10
  },
  "rateLimiterMaxRequest": 1000,
  "rateLimiterTimeSecond": 60,
  "jwtSecretKey": "your-jwt-secret",
  "jwtExpirationTime": 1440
}
```

> **Catatan:** Jika `config.json` gagal dibaca, aplikasi akan otomatis fallback mengambil config dari **Consul** menggunakan variabel di `.env`.

### 4. Jalankan dengan Docker Compose (Rekomendasi)

```bash
docker compose up -d --build
```

Perintah ini akan menjalankan:

- **PostgreSQL 15** di port `5432`
- **User Service** di port `8001`

### 5. Jalankan Secara Manual (Tanpa Docker)

```bash
# Install dependencies
go mod tidy

# Build
go build -o user-service

# Run
./user-service
```

Atau gunakan **Makefile**:

```bash
# Build project
make build

# Jalankan dengan hot reload (development)
make watch-prepare   # Install air (pertama kali saja)
make watch           # Run dengan hot reload
```

## 🐳 Docker

### Build Image Manual

```bash
# Build image
make docker-build tag=1.0.0

# Push ke Docker Hub
make docker-push tag=1.0.0
```

### Docker Compose

```bash
# Start semua service
make docker-compose

# Atau langsung
docker compose up -d --build --force-recreate
```

## 🚀 CI/CD Pipeline (Jenkins)

Pipeline Jenkins otomatis berjalan setiap push ke branch `main` atau `development`:

1. ✉️ **Check Commit Message** — Skip jika ada tag `[skip ci]`
2. 📥 **Checkout Code** — Clone repo sesuai target branch
3. 🐳 **Build & Push Docker Image** — Build image dan push ke Docker Hub
4. ✏️ **Update docker-compose.yaml** — Update versi image di file compose
5. 📤 **Commit & Push** — Commit perubahan versi ke GitHub
6. 🚀 **Deploy to Server** — SSH ke server, pull code terbaru, dan jalankan container

## 🔒 Authentication

Aplikasi menggunakan **dual authentication**:

1. **JWT Bearer Token** — Dikirim di header `Authorization: Bearer <token>`
2. **API Key** — Hash SHA-256 dari `serviceName + signatureKey + requestAt`, dikirim di header:
   - `x-api-key`: Hasil hash
   - `x-service-name`: Nama service
   - `x-request-at`: Timestamp request

## 📝 License

© Mini Soccer Project
