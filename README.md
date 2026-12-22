# **GIA Starter App — Clean Architecture**

[![License](https://img.shields.io/badge/license-MIT-green.svg)](LICENSE)
[![Maintenance](https://img.shields.io/badge/maintained-yes-brightgreen.svg)](https://github.com/saul-paulus/gia-starter-app-v1)
[![Go Version](https://img.shields.io/github/go-mod/go-version/saul-paulus/gia-starter-app-v1?style=flat-square&color=00ADD8&logo=go)](https://golang.org/)
[![Gin Framework](https://img.shields.io/badge/Framework-Gin-0081CB?style=flat-square&logo=go)](https://gin-gonic.com/)

A professional-grade backend starter kit built with **Golang** and **Gin**. Follows **Modular Clean Architecture** (Ports & Adapters) — designed for scalability, maintainability, and testability from day one.

---

## 📖 Table of Contents

- [✨ Features](#-features)
- [🛠️ Tech Stack](#️-tech-stack)
- [🏗️ Architecture Overview](#️-architecture-overview)
- [📁 Project Structure](#-project-structure)
- [⚙️ Getting Started](#️-getting-started)
- [📜 Makefile Commands](#-makefile-commands)
- [🌱 Seeding](#-seeding)
- [🛠️ CLI Module Generator](#️-cli-module-generator)
- [📚 API Documentation](#-api-documentation)
- [🧪 Testing](#-testing)
- [🧩 Menambah Module Baru / Adding a New Module](use-flow.md) · [🇬🇧 English](use-flow.en.md)
- [🧑‍🏫 Menulis Ulang Projek dari Nol](build-from-scratch.md)
- [📄 License](#-license)

---

## ✨ Features

- **Modular Clean Architecture** — Pure domain models, ports, and infrastructure adapters; business logic has no framework/DB dependencies
- **Dependency Injection** — Manual wiring in the composition root for easier testing and maintenance
- **JWT Authentication & Role Authorization** — Login returns an HS256 access token and a rotating opaque refresh token; admin endpoints re-check active status, role, and access-token revocation against the database on each request
- **Brute-force Protection** — Fixed-window in-memory rate limiting on `/auth/login` and `/auth/refresh` with `429` + `Retry-After`
- **Token Revocation (Logout)** — Logout revokes the current access token (`jti` denylist) and optionally the refresh token; refresh tokens are hashed (SHA-256) and rotated on use
- **Protected Swagger UI** — Public outside production; in production requires an admin Bearer token, or can be disabled entirely via `SWAGGER_ENABLED=false`
- **User CRUD** — Public registration plus admin-only list, detail, partial update, and soft-delete with safe DTOs (no password exposure) and self-modification guards
- **RESTful API** — Built with the high-performance Gin framework
- **Database Integration** — GORM with PostgreSQL and `context.Context` propagation across all layers
- **Automated Migrations** — Versioned schema changes using `sql-migrate`
- **Swagger Documentation** — Self-documenting API using `swag`
- **Structured Logging** — High-performance logging with Uber's `zap`
- **Configuration Management** — Flexible config via Viper (`.env` + YAML) with fail-fast validation
- **Live Reload** — Faster development cycles with `Air`
- **CLI Module Generator** — Artisan-style scaffolding for new modules
- **Database Seeder** — Env-driven admin seeder plus optional development sample user
- **Unit Testing** — Ports isolated with manual mocks; DB queries tested with `testify` + `sqlmock`

---

## 🚀 Tech Stack

| Component      | Technology                                                                                         | Purpose                               |
| :------------- | :------------------------------------------------------------------------------------------------- | :------------------------------------ |
| **Language**   | [Go 1.25+](https://golang.org/)                                                                    | Core programming language             |
| **Framework**  | [Gin Gonic](https://gin-gonic.com/)                                                                | High-performance HTTP routing         |
| **ORM**        | [GORM](https://gorm.io/)                                                                           | Database interaction and mapping      |
| **Database**   | [PostgreSQL](https://www.postgresql.org/)                                                          | Relational data persistence           |
| **Migration**  | [sql-migrate](https://github.com/rubenv/sql-migrate)                                               | Database schema version control       |
| **Config**     | [Viper](https://github.com/spf13/viper)                                                            | Multi-format configuration management |
| **Logging**    | [Uber Zap](https://github.com/uber-go/zap)                                                         | Fast, structured logging              |
| **Auth**       | [golang-jwt/jwt/v5](https://github.com/golang-jwt/jwt/v5) + `golang.org/x/crypto/bcrypt`           | Access tokens & password hashing      |
| **Docs**       | [Swagger](https://github.com/swaggo/swag)                                                          | Automatic API documentation           |
| **Validation** | [Go Validator](https://github.com/go-playground/validator)                                         | Request data validation               |
| **Testing**    | [Testify](https://github.com/stretchr/testify) + [sqlmock](https://github.com/DATA-DOG/go-sqlmock) | Unit testing & DB mocking             |
| **Dev Tool**   | [Air](https://github.com/cosmtrek/air)                                                             | Live reloading during development     |

---

## 🏗️ Architecture Overview

This kit follows **Clean Architecture / Ports & Adapters** — the domain is pure Go, use cases depend only on ports (interfaces), and frameworks/databases live in infrastructure adapters.

### Dependency Flow

```mermaid
graph TD
    HTTP["Interfaces / Delivery (Gin handlers & middleware)"] --> App["Application (services / use cases)"]
    App --> Ports["Ports (interfaces: repositories, hasher, issuer/parser, clock, refresh/revocation stores)"]
    App --> Domain["Domain (pure entities, value objects, invariants)"]
    Infra["Infrastructure (GORM models/repos, bcrypt, JWT, rate limiter, authorizer)"] -. implements .-> Ports
    HTTP -. uses .-> Mapper["httpx.WriteError (HTTP error mapping)"]
    Config["Platform (config, database, logger)"] --> Infra
    Bootstrap["bootstrap / router (composition root)"] --> HTTP
    Bootstrap --> Infra
```

Dependencies point **inward**: `domain` has no Gin/GORM/JWT/bcrypt imports, and `services` never import concrete adapters. Driver-specific not-found errors are translated to `ports.ErrNotFound` by repository adapters.

### Layer Responsibilities

| Layer                    | Directory                            | Responsibility                                                       |
| :----------------------- | :----------------------------------- | :------------------------------------------------------------------- |
| **HTTP / Interfaces**    | `interfaces` = `http/`, `middleware/` | Bind & validate request, propagate context, rate limit, authenticate, call service, map errors |
| **Application**          | `services/`                          | Business rules & orchestration via ports                             |
| **Domain**               | `domain/`                            | Pure entities, value objects, validation/invariants                  |
| **Ports**                | `ports/`                             | Interfaces for repositories and technical capabilities              |
| **Infrastructure**       | `infrastructure/`                    | GORM models + mappers, repos, bcrypt/JWT/refresh adapters, rate limiter, authorizer |
| **HTTP Error Mapping**   | `internal/shared/httpx/`             | Map `*AppError` vs raw errors to a safe HTTP response                |

---

## 📁 Project Structure

```text
gia-starter-app-V1/
│
├── cmd/                          # Application entry points
│   ├── api/main.go               # HTTP server entry point (Swagger annotations)
│   ├── cli/main.go               # CLI module generator entry point
│   └── seed/main.go              # Database seeder entry point
│
├── internal/                     # Private application code
│   ├── bootstrap/                # Fail-fast config check & app initialization
│   │   └── bootstrap.go
│   │
│   ├── modules/                  # Feature modules (bounded contexts)
│   │   ├── users/                # Users module
│   │   │   ├── domain/           # Pure User entity, PasswordHash, validations
│   │   │   ├── dto/              # Request & public response DTOs
│   │   │   ├── http/             # CRUD HTTP handlers
│   │   │   ├── ports/            # UserRepository, PasswordHasher
│   │   │   ├── infrastructure/
│   │   │   │   ├── persistence/  # GORM UserModel + mapper + repository
│   │   │   │   └── security/     # BcryptHasher adapter
│   │   │   ├── repositories/     # Compatibility wrappers + mocks/
│   │   │   ├── services/         # Registration & CRUD use cases
│   │   │   └── module.go         # DI wiring: repo → hasher → service → handler
│   │   │
│   │   └── auth/                 # Auth module (login and JWT)
│   │       ├── domain/           # Pure AuthAccount & RefreshToken models, token hashing
│   │       ├── dto/              # Login/Refresh/Logout requests & LoginResponse
│   │       ├── http/             # Login, Refresh, Logout handlers
│   │       ├── ports/            # AuthRepository, TokenIssuer/Parser, PasswordVerifier, Clock, refresh & revocation stores
│   │       ├── infrastructure/
│   │       │   ├── persistence/  # GORM account/refresh/revocation models, mappers & repositories
│   │       │   └── security/     # JWTIssuer, JWTParser, BcryptVerifier, RandomRefreshTokenGenerator, SystemClock
│   │       ├── repositories/     # Compatibility wrappers + mocks/
│   │       ├── services/         # Login use case
│   │       └── module.go
│   │
│   ├── delivery/http/            # Global router & module registration
│   │   └── router.go
│   │
│   ├── infrastructure/           # Technical drivers
│   │   ├── authorization/        # GormUserAuthorizer (DB role/active check)
│   │   ├── config/config.go      # Viper config loader
│   │   ├── database/postgres.go  # GORM + PostgreSQL connection
│   │   ├── logger/zap.go         # Uber Zap logger setup
│   │   └── ratelimit/            # In-memory fixed-window rate limiter
│   │
│   ├── cli/                      # CLI module generator logic & templates
│   ├── seeder/                   # Admin & sample user seeders
│   │
│   └── shared/                   # Cross-cutting concerns
│       ├── auth/claims.go        # JWT claims & context keys
│       ├── constant/role.go      # RoleAdmin / RoleUser
│       ├── domain/model/         # BaseModel (ID, timestamps)
│       ├── errors/errors.go      # AppError & predefined errors
│       ├── httpx/                # HTTP error mapper (WriteError)
│       ├── middleware/           # Auth (with revocation), role, rate-limit & error handler
│       └── response/response.go  # Standardized API response helpers
│
├── configs/                      # Configuration files (YAML)
├── migrations/                   # SQL migration scripts (sql-migrate)
├── pkg/                          # Public shared libraries (empty / reserved)
├── scripts/                      # Shell scripts for CI/CD (empty / reserved)
├── storage/logs/                 # Application log files (gitignored)
├── docs/                         # Auto-generated Swagger files
└── test/                         # Integration / e2e tests (empty / reserved)
```

---

## ⚙️ Getting Started

### Prerequisites

- **Go 1.25+** installed
- **PostgreSQL** instance running
- **sql-migrate** installed:
  ```bash
  go install github.com/rubenv/sql-migrate/...@latest
  ```
- **swag** installed:
  ```bash
  go install github.com/swaggo/swag/cmd/swag@latest
  ```

### Setup

1. **Clone & Install Dependencies**

   ```bash
   git clone https://github.com/saul-paulus/gia-starter-app-v1.git
   cd gia-starter-app-v1
   go mod tidy
   ```

2. **Configure Environment**

   ```bash
   cp .env.example .env
   # Edit .env — set database values, JWT_SECRET (minimum 32 bytes), and admin seed credentials
   ```

   > [!IMPORTANT]
   > Startup fails fast when `JWT_SECRET` is shorter than 32 bytes, `JWT_TTL_MINUTES <= 0`, `REFRESH_TOKEN_TTL_MINUTES <= 0`, `LOGIN_RATE_LIMIT <= 0`, `LOGIN_RATE_WINDOW_SECONDS <= 0`, or `APP_PORT` is outside `1..65535` (`internal/bootstrap/bootstrap.go`).

   **Security configuration** (defaults in `configs/config.yaml`, override via `.env`):

   | Variable | Default | Description |
   | :------- | :------ | :---------- |
   | `JWT_SECRET` | _required_ | HS256 signing key, at least 32 bytes |
   | `JWT_TTL_MINUTES` | `60` | Access token lifetime |
   | `REFRESH_TOKEN_TTL_MINUTES` | `10080` | Refresh token lifetime (7 days) |
   | `LOGIN_RATE_LIMIT` | `10` | Max login/refresh attempts per client IP per window |
   | `LOGIN_RATE_WINDOW_SECONDS` | `60` | Rate-limit window length |
   | `SWAGGER_ENABLED` | `true` | Set `false` to disable `/swagger/*any` completely |

   > [!NOTE]
   > The rate limiter is in-memory and keyed by the direct peer IP (`RemoteIP`), so `X-Forwarded-For` cannot bypass it. For multi-instance deployments, replace `ratelimit.MemoryLimiter` with a shared store behind the `middleware.RateLimiter` port, and configure trusted proxies explicitly if needed.

   > [!NOTE]
   > `Makefile` memuat `.env` otomatis untuk perintah `make migrate-*` (karena `dbconfig.yml` memakai `${DB_*}` dari environment shell). Aplikasi Go (`cmd/api`, `cmd/seed`) membaca `.env` dan YAML via Viper.

3. **Run Migrations**

   ```bash
   make migrate-up
   ```

4. **Seed Initial Data** _(optional)_

   ```bash
   make seed
   ```

5. **Run the Application**

   ```bash
   # Standard
   go run cmd/api/main.go

   # With hot-reload (recommended for development)
   air
   ```

   > [!NOTE]
   > `.air.toml` masuk `.gitignore`; pada clone bersih jalankan `air init` terlebih dahulu jika file tersebut belum ada.

The server starts at **`http://localhost:8081`** (configurable via `APP_PORT`).

---

## 📜 Makefile Commands

| Command                     | Description                                |
| :-------------------------- | :----------------------------------------- |
| `make migrate-status`       | Show current migration status              |
| `make migrate-up`           | Apply all pending migrations               |
| `make migrate-down`         | Roll back the most recent migration        |
| `make migrate-new name=...` | Create a new timestamped migration file    |
| `make make-module name=...` | Scaffold a new module                      |
| `make seed`                 | Seed admin and (optional) sample user      |

---

## 🌱 Seeding

Populate your database with initial data via:

```bash
make seed
```

There are **no hardcoded credentials**. All seed values come from `.env` / environment variables.

### 1. Admin user (required for `make seed`)

Set in `.env`:

```dotenv
SEED_ADMIN_EMAIL=admin@example.com
SEED_ADMIN_USERNAME=Administrator
SEED_ADMIN_PASSWORD=       # 12–72 bytes
```

The seeder checks whether the email already exists (idempotent) and creates an active admin (`RoleAdmin`) with a bcrypt-hashed password otherwise.

Production seeding is blocked unless `ALLOW_ADMIN_SEED=true` is explicitly configured.

### 2. Sample regular user (optional, development only)

For local development you can also seed an example non-admin user (`RoleUser`) to test login with limited permissions:

```dotenv
SEED_SAMPLE_USER_EMAIL=sample@example.com
SEED_SAMPLE_USER_USERNAME=SampleUser
SEED_SAMPLE_USER_PASSWORD= # 12–72 bytes
```

- Leave **all three empty** to skip; if any is set, all three are required (including a 12–72 byte password).
- Automatically skipped when `APP_ENV=production`, even if `ALLOW_ADMIN_SEED=true`.
- Same validation (email, username 3–100 chars, password 12–72 bytes) and idempotency as the admin seeder.

> [!NOTE]
> Run `make migrate-up` **before** running the seeder to ensure the schema is up to date.

---

## 🛠️ CLI Module Generator

Scaffold a new module with a single command:

```bash
make make-module name=product
```

This creates the basic scaffold (`internal/cli/make_module.go` + `*_template.go`):

```text
internal/modules/product/
├── http/product_handler.go            # HTTP handler
├── services/product_service.go        # Service skeleton
├── repositories/product_repository.go # Repository skeleton (GORM)
├── domain/                            # Empty directory
├── dto/                               # Empty directory
├── models/                            # Empty directory
└── module.go                          # DI wiring & route registration
```

> [!TIP]
> After generating a module, register it in `internal/delivery/http/router.go` by initializing `NewModule(db)` and calling `.Register(v1, authenticate, adminOnly)` (atau middleware yang dibutuhkan modul tersebut).
> The generated scaffold follows the older module layout (`Register(r *gin.RouterGroup)`); to align with this project's Clean Architecture, add `ports/`, `infrastructure/{persistence,security}`, pure domain entities/mappers, `ports.ErrNotFound` mapping, dan `httpx.WriteError` wiring as done in `users` and `auth`.
>
> Untuk panduan lengkap dari migrasi, ports/adapters, service, handler, tes, hingga Swagger & README, lihat **[use-flow.md](use-flow.md)** (🇮🇩) / **[use-flow.en.md](use-flow.en.md)** (🇬🇧) — contoh modul `product`.

---

## 📚 API Documentation

### Swagger UI

Interactive Swagger UI tersedia di:
**[http://localhost:8081/swagger/index.html](http://localhost:8081/swagger/index.html)**

- Di luar `production`: dapat diakses publik.
- Di `production`: memerlukan `Authorization: Bearer <access_token>` dengan role admin (`401`/`403` untuk lainnya).
- `SWAGGER_ENABLED=false` menonaktifkan rute Swagger sepenuhnya (`404`).

Generate atau update dokumentasi setelah menambahkan endpoint baru:

```bash
~/go/bin/swag init -g cmd/api/main.go --output docs
```

> [!TIP]
> Install `swag` sekali dengan: `go install github.com/swaggo/swag/cmd/swag@latest`

---

### Base URL & Response Format

**Base URL:** `http://localhost:8081/api/v1`

Semua endpoint menggunakan format response yang konsisten:

```json
// ✅ Success
{
  "success": true,
  "response_code": 200,
  "message": "...",
  "data": {}
}

// ❌ Error
{
  "success": false,
  "response_code": 400,
  "message": "...",
  "error": { "code": "ERROR_CODE" }
}
```

---

### API Reference

#### 🟢 System

| Method | Endpoint         | Deskripsi                      |
| :----: | :--------------- | :----------------------------- |
| `GET`  | `/api/v1/health` | Health check — status aplikasi |

**`GET /api/v1/health`**

```json
// 200 OK
{
  "success": true,
  "response_code": 200,
  "message": "Health check OK",
  "data": { "status": "UP OK" }
}
```

---

#### 🔐 Auth

| Method | Endpoint              | Deskripsi                                        | Auth / Rate limit |
| :----: | :-------------------- | :----------------------------------------------- | :---------------- |
| `POST` | `/api/v1/auth/login`  | Login, mendapatkan access + refresh token        | Rate limited      |
| `POST` | `/api/v1/auth/refresh` | Rotasi refresh token & access token baru         | Rate limited      |
| `POST` | `/api/v1/auth/logout`  | Cabut access token (dan opsional refresh token)  | Bearer token      |

Request body:

```json
{
  "email": "user@example.com",
  "password": "secretpassword"
}
```

| Field      | Type     | Validasi                        |
| :--------- | :------- | :------------------------------ |
| `email`    | `string` | required, format email, max=254 |
| `password` | `string` | required, min=8, max=72 byte    |

```json
// 200 OK
{
  "success": true,
  "response_code": 200,
  "message": "Login successful",
  "data": {
    "access_token": "<jwt>",
    "refresh_token": "<opaque-token>",
    "token_type": "Bearer",
    "expires_in": 3600
  }
}

// 401 — email/password salah atau user non-aktif
{ "success": false, "response_code": 401, "message": "invalid email or password", "error": { "code": "INVALID_CREDENTIALS" } }

// 400 — validasi gagal
{ "success": false, "response_code": 400, "message": "invalid login request", "error": { "code": "VALIDATION_ERROR" } }

// 429 — terlalu banyak percobaan (header Retry-After)
{ "success": false, "response_code": 429, "message": "too many attempts, please try again later", "error": { "code": "RATE_LIMIT_EXCEEDED" } }
```

Gunakan `data.access_token` pada header `Authorization: Bearer <token>` untuk endpoint yang dilindungi. Token diverifikasi (HS256, issuer/audience/expiry/`jti`), status pencabutan dicek terhadap tabel `revoked_access_tokens`, dan peran/status user dicek kembali ke database pada setiap permintaan.

**`POST /api/v1/auth/refresh`** — body `{ "refresh_token": "<opaque-token>" }`

- Memvalidasi hash SHA-256 refresh token (belum kedaluwarsa / belum dicabut) dan memastikan user masih aktif.
- Mengeluarkan access token baru, **memutar** refresh token (token lama dicabut secara atomik, token baru dikembalikan), dan mengembalikan struktur `data` yang sama dengan login.
- Error: `400 VALIDATION_ERROR`, `401 INVALID_REFRESH_TOKEN`, `429 RATE_LIMIT_EXCEEDED`, `500 INTERNAL`.

**`POST /api/v1/auth/logout`** — memerlukan `Authorization: Bearer <access_token>`; body opsional `{ "refresh_token": "<opaque-token>" }`

- Mencabut `jti` access token saat ini (request berikutnya dengan token yang sama ditolak `401 UNAUTHORIZED`) dan mencabut refresh token bila diberikan.
- Mengembalikan `200` `"Logout successful"`; token yang sudah dicabut tidak dapat dipakai lagi.

#### 👤 Users

| Method   | Endpoint           | Deskripsi                                       | Auth |
| :------: | :----------------- | :---------------------------------------------- | :--- |
| `POST`   | `/api/v1/users`    | Registrasi publik dengan role user (`RoleUser`)  | Publik |
| `GET`    | `/api/v1/users`    | Daftar semua user belum soft-deleted (termasuk `is_active=false`) | Admin |
| `GET`    | `/api/v1/users/:id`| Detail user berdasarkan ID                       | Admin |
| `PUT`    | `/api/v1/users/:id`| Update sebagian field user                       | Admin |
| `DELETE` | `/api/v1/users/:id`| Soft-delete user (mengisi `deleted_at`)           | Admin |

Semua endpoint manajemen user memerlukan `Authorization: Bearer <token>` dengan role admin aktif; menghasilkan `401 UNAUTHORIZED` bila token tidak valid/expired/dicabut dan `403 FORBIDDEN` bila bukan admin atau user non-aktif. Response user tidak pernah memuat `password`.

Response `data` untuk `GET` / `PUT`:

```json
{
  "id": 1,
  "username": "saul paulus",
  "email": "saulpaulus17@gmail.com",
  "role_id": 1,
  "is_active": true,
  "created_at": "2026-03-26T01:52:02.225709Z",
  "updated_at": "2026-03-26T01:52:02.225709Z"
}
```

**`POST /api/v1/users`** — Create User (publik)

Request Body:

```json
{
  "username": "john_doe",
  "email": "john@example.com",
  "password": "secretpassword"
}
```

| Field      | Type     | Validasi                        |
| :--------- | :------- | :------------------------------ |
| `username` | `string` | required, min=3, max=100        |
| `email`    | `string` | required, format email, max=254 |
| `password` | `string` | required, 8–72 byte             |

Responses:

```json
// 201 Created
{ "success": true, "response_code": 201, "message": "User created successfully" }

// 400 — validasi gagal
{ "success": false, "response_code": 400, "message": "...", "error": { "code": "VALIDATION_ERROR" } }

// 409 — email sudah terdaftar
{ "success": false, "response_code": 409, "message": "Email already registered", "error": { "code": "EMAIL_EXISTS" } }

// 500 — internal error
{ "success": false, "response_code": 500, "message": "an unexpected error occurred", "error": { "code": "INTERNAL" } }
```

**`GET /api/v1/users`** — mengembalikan `{ "success": true, "response_code": 200, "message": "Users retrieved successfully", "data": [...] }` (daftar kosong → `[]`).

**`GET /api/v1/users/:id`** — `200` dengan `data` user, atau `400 VALIDATION_ERROR` (ID bukan angka positif) / `404 NOT_FOUND`.

**`PUT /api/v1/users/:id`** — body JSON wajib (minimal `{}`); field yang tidak dikirim tidak berubah:

```json
{
  "username": "john_doe",
  "email": "john@example.com",
  "password": "newsecretpassword",
  "role_id": 2,
  "is_active": false
}
```

- `username` 3–100 karakter, `email` valid, `password` 8–72 byte (di-hash ulang bcrypt), `role_id` `1` (admin) atau `2` (user), `is_active` boolean.
- Email/username unik dicek sebelum update dan juga saat constraint `23505`; konflik → `409 EMAIL_EXISTS` / `409 USERNAME_EXISTS`.
- Admin tidak dapat menonaktifkan atau menurunkan role akunnya sendiri (`403 FORBIDDEN`).
- `200` dengan `data` user terbaru; `404 NOT_FOUND` bila ID tidak ada.

**`DELETE /api/v1/users/:id`** — soft-delete (`deleted_at` diisi); `200` `"User deleted successfully"`, `403 FORBIDDEN` bila menghapus akun sendiri, `404 NOT_FOUND` bila ID tidak ada. User yang sudah dihapus tidak dikembalikan oleh `GET /users`, `GET /users/:id`, maupun login.

---

### Error Codes

| Code                  | HTTP | Deskripsi                 |
| :-------------------- | :--- | :------------------------ |
| `VALIDATION_ERROR`    | 400  | Input request tidak valid |
| `EMAIL_EXISTS`        | 409  | Email sudah terdaftar     |
| `USERNAME_EXISTS`     | 409  | Username sudah terdaftar  |
| `USER_EXISTS`         | 409  | User sudah terdaftar      |
| `INVALID_CREDENTIALS` | 401  | Email atau password salah |
| `INVALID_REFRESH_TOKEN` | 401 | Refresh token tidak valid, kedaluwarsa, atau dicabut |
| `BAD_REQUEST`         | 400  | Request tidak valid       |
| `UNAUTHORIZED`        | 401  | Authentication diperlukan / token dicabut |
| `FORBIDDEN`           | 403  | Akses ditolak             |
| `NOT_FOUND`           | 404  | Resource tidak ditemukan  |
| `RATE_LIMIT_EXCEEDED` | 429  | Terlalu banyak percobaan login/refresh |
| `INTERNAL`            | 500  | Internal server error     |

---

## 🧪 Testing

### Run All Tests

```bash
go test ./... -v
```

### Run Tests Per Layer

```bash
# Users service (mock ports)
go test ./internal/modules/users/services/... -v

# Users repository & persistence mapping (sqlmock)
go test ./internal/modules/users/repositories/... -v

# Auth service (login/refresh/logout) & token/security/persistence adapters
go test ./internal/modules/auth/... -v

# Rate limiter, middleware, HTTP error mapper, config, seeder, router
go test ./internal/infrastructure/ratelimit ./internal/shared/middleware ./internal/shared/httpx ./internal/infrastructure/config ./internal/seeder ./internal/delivery/http -v

# All users module tests
go test ./internal/modules/users/... -v
```

### Run with Coverage

```bash
go test ./internal/modules/users/... -cover
```

Approximate coverage saat ini:

- **Users repository**: `100%`
- **Services**: `~82–88%` (users `82.2%`, auth `87.5%`)
- **Security adapters**: `~80–84%`
- **Rate limiter**: `100%`

### Test Structure

```text
internal/
├── modules/users/
│   ├── http/users_handler_test.go   # CRUD handler tests
│   ├── services/
│   │   ├── user_service.go
│   │   ├── user_service_test.go      # Registration unit tests (mock ports)
│   │   └── user_crud_test.go         # Get/List/Update/Delete unit tests
│   ├── repositories/
│   │   ├── user_repository.go
│   │   ├── user_repository_test.go   # sqlmock + GORM tests
│   │   └── mocks/user_repository_mock.go
│   └── infrastructure/security/
│       └── bcrypt_hasher_test.go
├── modules/auth/
│   ├── http/auth_handler_test.go
│   ├── services/auth_service_test.go
│   └── infrastructure/
│       ├── security/*_test.go       # JWT issuer/parser, refresh generator, bcrypt
│       └── persistence/*_test.go    # Account repo, refresh & revocation stores (sqlmock)
├── shared/middleware/               # Auth/revocation, role, rate-limit tests
├── shared/httpx/error_mapper_test.go
├── infrastructure/ratelimit/memory_limiter_test.go
├── infrastructure/config/config_test.go
├── delivery/http/router_test.go     # Swagger gating, rate limit, logout auth
└── seeder/user_seeder_test.go
```

---

## 📄 License

This project is licensed under the **MIT License**. See the [LICENSE](LICENSE) file for details.
