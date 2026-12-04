<div align="center">

# 🏦 MIS Content Service

![Go](https://img.shields.io/badge/Go-1.22+-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![Gin](https://img.shields.io/badge/Gin-Framework-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![MySQL](https://img.shields.io/badge/MySQL-8.0-4479A1?style=for-the-badge&logo=mysql&logoColor=white)
![GORM](https://img.shields.io/badge/GORM-v2-00ADD8?style=for-the-badge&logo=go&logoColor=white)

REST API service migration from **Laravel 5.8** to **Go** for Home Banner and Announcement features.

</div>

---

## 📋 Overview

This service handles the **Home Banner** and **Announcement** features previously managed by a Laravel monolith. The API contract is kept identical to the Laravel implementation so the Vue.js frontend requires zero changes.

## 🚀 Tech Stack

| Layer | Technology |
|-------|-----------|
| Language | Go 1.22+ |
| Framework | Gin v1.9 |
| ORM | GORM v2 |
| Database | MySQL 8.0 |
| Architecture | Layered (Handler → Service → Repository) |

## 📁 Project Structure

```
mis-content-service/
├── cmd/server/          # Entry point
├── internal/
│   ├── config/          # Environment config
│   ├── database/        # Database connection
│   ├── model/           # Database models
│   ├── dto/             # Request & response structs
│   ├── repository/      # Database queries
│   ├── service/         # Business logic
│   ├── handler/         # HTTP handlers
│   ├── middleware/       # SSO middleware
│   └── router/          # Route definitions
├── pkg/
│   ├── response/        # JSON response helper
│   ├── validator/       # Laravel-style validator
│   └── storage/         # File upload helper
└── migrations/          # SQL migration files
```

## 🔌 API Endpoints

### Home Banner

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/v1/home-banner` | Get active banner |
| POST | `/api/v1/home-banner/list-all` | Get all banners |
| POST | `/api/v1/home-banner/create` | Create banner |
| POST | `/api/v1/home-banner/:id` | Get banner by ID |
| POST | `/api/v1/home-banner/:id/edit` | Update banner |
| POST | `/api/v1/home-banner/:id/activate` | Activate banner |
| POST | `/api/v1/home-banner/:id/destroy` | Delete banner |

### Announcement

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/v1/announcement` | Get active announcements |
| POST | `/api/v1/announcement/list-all` | Get all announcements |
| POST | `/api/v1/announcement/create` | Create announcement |
| POST | `/api/v1/announcement/:id` | Get announcement by ID |
| POST | `/api/v1/announcement/:id/edit` | Update announcement |
| POST | `/api/v1/announcement/:id/destroy` | Delete announcement |

## ⚙️ Getting Started

### Prerequisites
- Go 1.22+
- MySQL 8.0+

### Installation

**1. Clone repository**
```bash
git clone https://github.com/FathihAkbar/mis-content-service.git
cd mis-content-service
```

**2. Setup environment**
```bash
cp .env.example .env
# Edit .env sesuai konfigurasi database kamu
```

**3. Create database**
```sql
CREATE DATABASE mis_content_db;
```

**4. Run migration**
```bash
mysql -u root -p mis_content_db < migrations/000001_create_announcements.up.sql
mysql -u root -p mis_content_db < migrations/000002_create_home_banners.up.sql
mysql -u root -p mis_content_db < migrations/000003_seed.sql
```

**5. Run server**
```bash
go run cmd/server/main.go
```

Server berjalan di `http://localhost:8080`

## 📝 Response Format

```json
{
    "status_code": 200,
    "data": {}
}
```

Validation error:
```json
{
    "status_code": 200,
    "total_row": 422,
    "data": {
        "field": ["The field is required."]
    }
}
```

## 🔑 Key Features

- ✅ Identical API contract with Laravel legacy
- ✅ Single active banner enforcement via DB transaction
- ✅ File upload with content-type validation
- ✅ Laravel-style validation error messages
- ✅ Automatic file cleanup on transaction failure
- ✅ Path traversal protection on file deletion
- ✅ Connection pooling

## 👨‍💻 Author

**Fathih Akbar** — Junior AI Engineer