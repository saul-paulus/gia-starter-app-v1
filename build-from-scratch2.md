# Go Backend Development Roadmap

**Project:** G1A Starter App V1  
**Language:** Go  
**Architecture:** Modular Monolith + Clean Architecture + DDD  
**Database:** PostgreSQL  
**ORM:** GORM  
**API:** REST API

---

# 1. Project Overview

Project ini dibangun sebagai REST API menggunakan Go dengan pendekatan Modular Monolith.

Tujuan pembangunan:

1. Memahami fundamental Go backend development.
2. Memahami Clean Architecture dan Domain-Driven Design.
3. Membangun koneksi PostgreSQL menggunakan GORM.
4. Mengelola database menggunakan SQL Migration.
5. Membangun Users Module.
6. Membangun Authentication menggunakan JWT.
7. Mengimplementasikan Middleware dan Authorization.
8. Menerapkan Unit Testing dan Integration Testing.
9. Membangun aplikasi yang siap dikembangkan untuk production.

## Prinsip Pengembangan

- Menulis kode secara manual.
- Memahami setiap komponen sebelum implementasi.
- Tidak menyalin keseluruhan source code dari tutorial.
- Mengutamakan Go idiomatic code.
- Menghindari overengineering.
- Mengembangkan arsitektur secara bertahap.
- Setiap fase harus memiliki pengujian.

---

# 2. Technology Stack

| Komponen          | Teknologi               | Keterangan                |
| ----------------- | ----------------------- | ------------------------- |
| Language          | Go                      | Backend language          |
| HTTP Framework    | Gin                     | REST API                  |
| ORM               | GORM                    | Database ORM              |
| Database          | PostgreSQL              | Relational database       |
| Migration         | golang-migrate          | Database versioning       |
| Configuration     | Viper                   | Configuration management  |
| Authentication    | JWT                     | Token authentication      |
| Password Hashing  | bcrypt                  | Password security         |
| Logger            | Uber Zap                | Structured logging        |
| Validation        | go-playground/validator | Request validation        |
| API Documentation | Swagger                 | API documentation         |
| Testing           | Go Testing              | Unit dan integration test |
| Container         | Docker                  | Application deployment    |

---

# 3. Architecture Overview

Arsitektur yang digunakan:

- Modular Monolith
- Clean Architecture
- Domain-Driven Design
- Dependency Injection
- Repository Pattern
- Ports and Adapters

## 3.1 Architecture Responsibilities

| Layer          | Responsibility                       |
| -------------- | ------------------------------------ |
| Domain         | Business entities dan business rules |
| DTO            | Request dan response data structures |
| Ports          | Interface atau kontrak dependency    |
| Services       | Application use cases                |
| Infrastructure | Implementasi teknis                  |
| HTTP           | HTTP handlers                        |
| Bootstrap      | Application initialization           |
| Shared         | Komponen lintas module               |

## 3.2 Dependency Direction

Prinsip utama:

- Domain tidak bergantung pada Infrastructure.
- Domain tidak bergantung pada HTTP framework.
- Services bergantung pada interface.
- Infrastructure mengimplementasikan interface.
- HTTP Handler memanggil Services.
- Bootstrap bertanggung jawab menghubungkan dependency.

---

# 4. Final Project Structure

Struktur target setelah seluruh fase selesai:

```text
g1a-starter-app-v1/
│
├── cmd/
│   ├── api/
│   │   └── main.go
│   ├── cli/
│   │   └── main.go
│   └── seed/
│       └── main.go
│
├── internal/
│   │
│   ├── bootstrap/
│   │   └── bootstrap.go
│   │
│   ├── modules/
│   │   │
│   │   ├── users/
│   │   │   ├── domain/
│   │   │   ├── dto/
│   │   │   ├── ports/
│   │   │   ├── infrastructure/
│   │   │   │   ├── persistence/
│   │   │   │   └── security/
│   │   │   ├── services/
│   │   │   ├── http/
│   │   │   └── module.go
│   │   │
│   │   └── auth/
│   │       ├── domain/
│   │       ├── dto/
│   │       ├── ports/
│   │       ├── infrastructure/
│   │       │   ├── persistence/
│   │       │   └── security/
│   │       ├── services/
│   │       ├── http/
│   │       └── module.go
│   │
│   ├── delivery/
│   │   └── http/
│   │       └── router.go
│   │
│   ├── infrastructure/
│   │   ├── config/
│   │   ├── database/
│   │   ├── logger/
│   │   ├── authorization/
│   │   └── ratelimit/
│   │
│   └── shared/
│       ├── auth/
│       ├── constant/
│       ├── domain/
│       ├── errors/
│       ├── middleware/
│       └── response/
│
├── configs/
├── migrations/
├── pkg/
├── scripts/
├── storage/
├── docs/
├── tests/
│
├── .env.example
├── .gitignore
├── Dockerfile
├── docker-compose.yml
├── Makefile
├── go.mod
├── go.sum
└── README.md
```

**Catatan:**

Struktur di atas merupakan target akhir, bukan struktur yang harus dibuat sekaligus.

Buat folder ketika memang sudah dibutuhkan oleh implementasi.

---

# 5. Development Roadmap

Pembangunan project dibagi menjadi 12 fase.

| Fase | Nama                       | Hasil                      |
| ---- | -------------------------- | -------------------------- |
| 01   | Foundation & Project Setup | Go application berjalan    |
| 02   | Configuration Management   | Configuration terintegrasi |
| 03   | Database Connection        | PostgreSQL terkoneksi      |
| 04   | Database Migration         | Database schema terkelola  |
| 05   | Shared Components          | Komponen bersama tersedia  |
| 06   | Users Module               | CRUD Users berjalan        |
| 07   | Authentication Module      | Login dan JWT berjalan     |
| 08   | Middleware & Authorization | Proteksi endpoint          |
| 09   | Router & Documentation     | API terdokumentasi         |
| 10   | Testing                    | Unit dan integration test  |
| 11   | Seeder & CLI               | Administrasi database      |
| 12   | Production Readiness       | Aplikasi siap deployment   |

---

# PHASE 01 — FOUNDATION & PROJECT SETUP

## Objective

Membangun fondasi aplikasi Go dan memastikan HTTP server berjalan.

## Tasks

### 1.1 Project Initialization

- [ ] Periksa versi Go.
- [ ] Buat direktori project.
- [ ] Inisialisasi Go Module.
- [ ] Inisialisasi Git repository.

Commands:

```bash
mkdir g1a-starter-app-v1
cd g1a-starter-app-v1

go mod init github.com/username/g1a-starter-app-v1

git init
```

### 1.2 Initial Folder Structure

Buat struktur awal:

```text
g1a-starter-app-v1/
├── cmd/
│   └── api/
│       └── main.go
│
├── internal/
│   ├── bootstrap/
│   │   └── bootstrap.go
│   │
│   └── delivery/
│       └── http/
│           └── router.go
│
├── configs/
├── migrations/
├── docs/
├── tests/
│
├── .env.example
├── .gitignore
├── go.mod
└── README.md
```

### 1.3 Application Entry Point

File:

```text
cmd/api/main.go
```

Responsibilities:

- [ ] Membuat package main.
- [ ] Membuat fungsi main().
- [ ] Memanggil bootstrap.
- [ ] Menjalankan HTTP server.
- [ ] Menangani application startup error.

### 1.4 Application Bootstrap

File:

```text
internal/bootstrap/bootstrap.go
```

Responsibilities:

- [ ] Inisialisasi aplikasi.
- [ ] Menyiapkan dependency.
- [ ] Menyiapkan router.
- [ ] Mengembalikan HTTP server atau application instance.

### 1.5 HTTP Router

File:

```text
internal/delivery/http/router.go
```

Responsibilities:

- [ ] Membuat Gin router.
- [ ] Membuat health endpoint.
- [ ] Mengatur routing dasar.

Endpoint:

```http
GET /health
```

Expected response:

```json
{
  "success": true,
  "message": "Application is running"
}
```

## Completion Criteria

- [ ] Go Module berhasil dibuat.
- [ ] Project dapat dijalankan.
- [ ] HTTP server berjalan.
- [ ] Health endpoint berhasil.
- [ ] Struktur package sesuai tanggung jawab.

---

# PHASE 02 — CONFIGURATION MANAGEMENT

## Objective

Membuat sistem konfigurasi terpusat menggunakan Viper.

## Folder Structure

```text
internal/
└── infrastructure/
    └── config/
        └── config.go

configs/
└── config.yaml

.env.example
```

## Configuration Requirements

Buat konfigurasi untuk:

- Application
- Database
- JWT
- Logger
- HTTP Server

Contoh konfigurasi:

```yaml
app:
  name: G1A Starter API
  environment: development
  port: 8080
  debug: true

database:
  host: localhost
  port: 5432
  user: postgres
  password: ""
  name: g1a_starter
  ssl_mode: disable

jwt:
  access_secret: ""
  refresh_secret: ""
  access_expiration: 15m
  refresh_expiration: 168h
```

Secret produksi wajib menggunakan environment variable atau secret manager.

## Tasks

- [ ] Pelajari Viper.
- [ ] Buat Config struct.
- [ ] Buat LoadConfig().
- [ ] Baca konfigurasi YAML.
- [ ] Baca environment variables.
- [ ] Implementasikan configuration validation.
- [ ] Integrasikan Config ke Bootstrap.
- [ ] Hindari logging password dan secret.

## Completion Criteria

- [ ] Konfigurasi berhasil dibaca.
- [ ] Environment variable dapat melakukan override.
- [ ] Konfigurasi wajib divalidasi.
- [ ] Aplikasi gagal startup jika konfigurasi tidak valid.

---

# PHASE 03 — DATABASE CONNECTION

## Objective

Membangun koneksi PostgreSQL menggunakan GORM.

## Folder Structure

```text
internal/
└── infrastructure/
    └── database/
        └── postgres.go
```

## Tasks

- [ ] Install GORM.
- [ ] Install PostgreSQL driver.
- [ ] Pelajari GORM connection.
- [ ] Buat NewPostgresConnection().
- [ ] Integrasikan konfigurasi database.
- [ ] Atur connection pooling.
- [ ] Implementasikan connection health check.
- [ ] Implementasikan connection error handling.
- [ ] Integrasikan database ke Bootstrap.

## Database Configuration

Parameter yang perlu diatur:

- Host
- Port
- Username
- Password
- Database Name
- SSL Mode
- Max Open Connections
- Max Idle Connections
- Connection Max Lifetime
- Connection Max Idle Time

## Testing

- [ ] Database aktif.
- [ ] Koneksi berhasil.
- [ ] Database tidak aktif.
- [ ] Username/password salah.
- [ ] Database tidak ditemukan.

## Completion Criteria

Aplikasi dapat melakukan koneksi PostgreSQL dan menangani kegagalan koneksi dengan benar.

---

# PHASE 04 — DATABASE MIGRATION

## Objective

Mengelola database schema menggunakan SQL migration.

Migration tool:

```text
golang-migrate
```

## Folder Structure

```text
migrations/
├── 000001_create_users_table.up.sql
├── 000001_create_users_table.down.sql
├── 000002_create_refresh_tokens_table.up.sql
└── 000002_create_refresh_tokens_table.down.sql
```

## Migration 001 — Users

Tabel:

```text
users
```

Kolom:

| Column        | Type        | Description           |
| ------------- | ----------- | --------------------- |
| id            | UUID        | Primary key           |
| name          | VARCHAR     | User name             |
| email         | VARCHAR     | Unique email          |
| password_hash | VARCHAR     | Password hash         |
| role          | VARCHAR     | User role             |
| is_active     | BOOLEAN     | Account status        |
| created_at    | TIMESTAMPTZ | Creation timestamp    |
| updated_at    | TIMESTAMPTZ | Update timestamp      |
| deleted_at    | TIMESTAMPTZ | Soft delete timestamp |

## Migration 002 — Refresh Tokens

Tabel:

```text
refresh_tokens
```

Kolom:

| Column     | Type        | Description          |
| ---------- | ----------- | -------------------- |
| id         | UUID        | Primary key          |
| user_id    | UUID        | Foreign key          |
| token_hash | VARCHAR     | Hashed refresh token |
| expires_at | TIMESTAMPTZ | Expiration           |
| revoked_at | TIMESTAMPTZ | Revocation timestamp |
| created_at | TIMESTAMPTZ | Creation timestamp   |

## Tasks

- [ ] Install golang-migrate.
- [ ] Pelajari migration up/down.
- [ ] Buat migration users.
- [ ] Buat migration refresh_tokens.
- [ ] Implementasikan primary key.
- [ ] Implementasikan foreign key.
- [ ] Implementasikan unique constraints.
- [ ] Implementasikan indexes.
- [ ] Uji migration up.
- [ ] Uji migration down.
- [ ] Uji migration version.

## Migration Commands

```bash
migrate create -ext sql -dir migrations -seq create_users_table
```

```bash
migrate -path migrations -database "$DATABASE_URL" up
```

```bash
migrate -path migrations -database "$DATABASE_URL" down 1
```

```bash
migrate -path migrations -database "$DATABASE_URL" version
```

## Completion Criteria

- [ ] Migration up berhasil.
- [ ] Migration down berhasil.
- [ ] Database schema sesuai.
- [ ] Foreign key bekerja.
- [ ] Unique constraint bekerja.
- [ ] Migration dapat dilacak versinya.

Gunakan SQL migration sebagai sumber utama schema. Jangan menggunakan GORM AutoMigrate untuk menggantikan migration.

---

# PHASE 05 — SHARED COMPONENTS

## Objective

Membangun komponen bersama yang digunakan oleh seluruh module.

## Folder Structure

```text
internal/
└── shared/
    ├── auth/
    │   └── claims.go
    │
    ├── constant/
    │   └── role.go
    │
    ├── domain/
    │   └── model/
    │       └── base_model.go
    │
    ├── errors/
    │   └── errors.go
    │
    ├── middleware/
    │
    └── response/
        └── response.go
```

## Tasks

### 5.1 Base Model

- [ ] Define BaseModel.
- [ ] UUID.
- [ ] CreatedAt.
- [ ] UpdatedAt.
- [ ] DeletedAt.

### 5.2 Application Errors

Buat error standar:

```text
ErrNotFound
ErrUnauthorized
ErrForbidden
ErrValidation
ErrConflict
ErrInternal
```

- [ ] Buat error types.
- [ ] Buat error constructors jika diperlukan.
- [ ] Buat error wrapping.
- [ ] Buat error mapping.

### 5.3 API Response

Standarkan response:

```json
{
  "success": true,
  "message": "Success",
  "data": {},
  "errors": null
}
```

- [ ] Success response.
- [ ] Error response.
- [ ] Validation response.
- [ ] Pagination response.

### 5.4 Role Constants

Role awal:

```text
RoleAdmin
RoleUser
```

## Completion Criteria

- [ ] BaseModel tersedia.
- [ ] Error handling konsisten.
- [ ] Response API konsisten.
- [ ] Role constants tersedia.

---

# PHASE 06 — USERS MODULE

## Objective

Membangun fitur manajemen pengguna.

## Folder Structure

```text
internal/modules/users/
│
├── domain/
│   └── user.go
│
├── dto/
│   ├── create_user.go
│   └── user_response.go
│
├── ports/
│   ├── user_repository.go
│   └── password_hasher.go
│
├── infrastructure/
│   ├── persistence/
│   │   ├── user_model.go
│   │   ├── user_mapper.go
│   │   └── gorm_user_repository.go
│   │
│   └── security/
│       └── bcrypt_hasher.go
│
├── services/
│   ├── create_user.go
│   ├── get_user.go
│   ├── update_user.go
│   └── delete_user.go
│
├── http/
│   └── user_handler.go
│
└── module.go
```

## Implementation Order

### 6.1 Domain Entity

File:

```text
domain/user.go
```

Tasks:

- [ ] Define User entity.
- [ ] Define user fields.
- [ ] Define business rules.
- [ ] Define account status.
- [ ] Define validation rules.

### 6.2 Repository Port

File:

```text
ports/user_repository.go
```

Tasks:

- [ ] Define UserRepository interface.
- [ ] Define Create.
- [ ] Define FindByID.
- [ ] Define FindByEmail.
- [ ] Define Update.
- [ ] Define Delete.
- [ ] Gunakan context.Context.

### 6.3 GORM Model

File:

```text
infrastructure/persistence/user_model.go
```

Tasks:

- [ ] Define database model.
- [ ] Define column mapping.
- [ ] Define constraints.
- [ ] Define indexes.

### 6.4 Mapper

File:

```text
infrastructure/persistence/user_mapper.go
```

Tasks:

- [ ] Convert GORM Model to Domain Entity.
- [ ] Convert Domain Entity to GORM Model.
- [ ] Hindari kebocoran persistence model ke HTTP layer.

### 6.5 GORM Repository

File:

```text
infrastructure/persistence/gorm_user_repository.go
```

Tasks:

- [ ] Implement UserRepository.
- [ ] Implement Create.
- [ ] Implement FindByID.
- [ ] Implement FindByEmail.
- [ ] Implement Update.
- [ ] Implement Delete.
- [ ] Implement error mapping.

### 6.6 Password Hasher

File:

```text
infrastructure/security/bcrypt_hasher.go
```

Tasks:

- [ ] Define PasswordHasher interface.
- [ ] Implement bcrypt hash.
- [ ] Implement password verification.
- [ ] Define bcrypt cost.
- [ ] Test password hashing.

### 6.7 User Services

Implement use cases:

- [ ] CreateUser.
- [ ] GetUser.
- [ ] ListUsers.
- [ ] UpdateUser.
- [ ] DeleteUser.

Business rules:

- Email tidak boleh duplikat.
- Password wajib di-hash.
- Password tidak boleh disimpan plaintext.
- User inactive tidak boleh login.
- Password hash tidak boleh dikembalikan ke client.

### 6.8 DTO

Tasks:

- [ ] CreateUserRequest.
- [ ] UpdateUserRequest.
- [ ] UserResponse.
- [ ] Validation.

### 6.9 HTTP Handler

Tasks:

- [ ] CreateUser handler.
- [ ] GetUser handler.
- [ ] ListUsers handler.
- [ ] UpdateUser handler.
- [ ] DeleteUser handler.
- [ ] Map service errors ke HTTP status.

### 6.10 Module Wiring

File:

```text
module.go
```

Tasks:

- [ ] Inject database repository.
- [ ] Inject password hasher.
- [ ] Initialize services.
- [ ] Initialize handlers.
- [ ] Register routes.

## API Endpoints

| Method | Endpoint          | Description |
| ------ | ----------------- | ----------- |
| POST   | /api/v1/users     | Create user |
| GET    | /api/v1/users     | List users  |
| GET    | /api/v1/users/:id | Get user    |
| PUT    | /api/v1/users/:id | Update user |
| DELETE | /api/v1/users/:id | Delete user |

## Completion Criteria

- [ ] CRUD users berhasil.
- [ ] Duplicate email ditolak.
- [ ] Password tersimpan dalam bentuk hash.
- [ ] User response tidak mengandung password hash.
- [ ] Repository menggunakan interface.
- [ ] Service dapat diuji secara terpisah.

---

# PHASE 07 — AUTHENTICATION MODULE

## Objective

Membangun authentication menggunakan JWT dan refresh token.

## Folder Structure

```text
internal/modules/auth/
│
├── domain/
│   ├── auth_account.go
│   └── refresh_token.go
│
├── dto/
│   ├── login_request.go
│   ├── refresh_request.go
│   └── login_response.go
│
├── ports/
│   ├── auth_repository.go
│   ├── token_issuer.go
│   ├── password_verifier.go
│   └── clock.go
│
├── infrastructure/
│   ├── persistence/
│   │   ├── auth_model.go
│   │   └── gorm_auth_repository.go
│   │
│   └── security/
│       ├── jwt_issuer.go
│       └── bcrypt_verifier.go
│
├── services/
│   ├── login.go
│   ├── refresh.go
│   └── logout.go
│
├── http/
│   └── auth_handler.go
│
└── module.go
```

## 7.1 Login

Endpoint:

```http
POST /api/v1/auth/login
```

Request:

```json
{
  "email": "admin@example.com",
  "password": "your-password"
}
```

Tasks:

- [ ] Create LoginRequest.
- [ ] Implement account lookup.
- [ ] Implement password verification.
- [ ] Validate account status.
- [ ] Generate access token.
- [ ] Generate refresh token.
- [ ] Store refresh token hash.
- [ ] Return authentication response.

## 7.2 JWT Access Token

Pelajari:

- JWT Header.
- JWT Payload.
- JWT Signature.
- Claims.
- Signing Algorithm.
- Expiration.
- Issuer.
- Subject.
- Token ID.

Claims yang direncanakan:

```text
sub
role
iat
exp
iss
jti
```

Tasks:

- [ ] Implement TokenIssuer interface.
- [ ] Implement JWT generation.
- [ ] Implement JWT validation.
- [ ] Validate signing algorithm explicitly.
- [ ] Validate issuer.
- [ ] Validate expiration.
- [ ] Validate claims.

Gunakan signing algorithm yang ditentukan secara eksplisit, misalnya HS256.

## 7.3 Refresh Token

Endpoint:

```http
POST /api/v1/auth/refresh
```

Tasks:

- [ ] Generate cryptographically secure random token.
- [ ] Hash token sebelum disimpan.
- [ ] Validate refresh token.
- [ ] Check expiration.
- [ ] Check revocation.
- [ ] Implement token rotation.
- [ ] Revoke old token.
- [ ] Issue new access token.

Refresh token menggunakan opaque random token lebih disarankan untuk desain awal ini.

## 7.4 Logout

Endpoint:

```http
POST /api/v1/auth/logout
```

Tasks:

- [ ] Identify active refresh token.
- [ ] Revoke refresh token.
- [ ] Prevent reuse.
- [ ] Return logout response.

Jika access token harus langsung dicabut, rancang mekanisme revocation tambahan.

## API Endpoints

| Method | Endpoint             | Description   |
| ------ | -------------------- | ------------- |
| POST   | /api/v1/auth/login   | Login         |
| POST   | /api/v1/auth/refresh | Refresh token |
| POST   | /api/v1/auth/logout  | Logout        |

## Completion Criteria

- [ ] Login berhasil.
- [ ] Login dengan password salah ditolak.
- [ ] JWT dapat diverifikasi.
- [ ] JWT expired ditolak.
- [ ] Refresh token berhasil.
- [ ] Refresh token lama tidak bisa digunakan kembali.
- [ ] Logout berhasil mencabut refresh token.

---

# PHASE 08 — MIDDLEWARE & AUTHORIZATION

## Objective

Melindungi endpoint menggunakan authentication dan authorization middleware.

## Folder Structure

```text
internal/shared/middleware/
├── authentication.go
├── authorization.go
└── error_handler.go
```

## 8.1 Authentication Middleware

Tasks:

- [ ] Read Authorization Header.
- [ ] Validate Bearer format.
- [ ] Extract JWT.
- [ ] Verify JWT signature.
- [ ] Validate expiration.
- [ ] Extract user identity.
- [ ] Store identity in request context.
- [ ] Reject unauthorized requests.

## 8.2 Authorization Middleware

Tasks:

- [ ] Extract user role.
- [ ] Define allowed roles.
- [ ] Validate access permission.
- [ ] Return 403 when forbidden.

## Access Matrix

| Endpoint          | Admin | User |
| ----------------- | ----- | ---- |
| GET /users        | Yes   | No   |
| GET /users/me     | Yes   | Yes  |
| POST /users       | Yes   | No   |
| DELETE /users/:id | Yes   | No   |

## Completion Criteria

- [ ] Request tanpa token ditolak.
- [ ] Invalid token ditolak.
- [ ] Expired token ditolak.
- [ ] Admin dapat mengakses endpoint admin.
- [ ] User tidak dapat mengakses endpoint admin.
- [ ] Authentication dan authorization terpisah.

---

# PHASE 09 — ROUTER & API DOCUMENTATION

## Objective

Menggabungkan seluruh module ke dalam HTTP router dan menyediakan dokumentasi API.

## Folder Structure

```text
internal/delivery/http/
└── router.go
```

## Route Structure

```text
/api/v1
│
├── /health
│
├── /auth
│   ├── POST /login
│   ├── POST /refresh
│   └── POST /logout
│
└── /users
    ├── POST /
    ├── GET /
    ├── GET /:id
    ├── PUT /:id
    └── DELETE /:id
```

## Tasks

- [ ] Create API router.
- [ ] Register Users Module.
- [ ] Register Auth Module.
- [ ] Register global middleware.
- [ ] Configure API versioning.
- [ ] Configure CORS.
- [ ] Configure Swagger.
- [ ] Document request and response.
- [ ] Test all endpoints.

Documentation endpoint:

```text
http://localhost:8080/swagger/index.html
```

## Completion Criteria

- [ ] Semua route terdaftar.
- [ ] Swagger tersedia.
- [ ] Request dan response terdokumentasi.
- [ ] Middleware diterapkan sesuai kebutuhan.

---

# PHASE 10 — TESTING

## Objective

Memastikan setiap module dapat diuji secara independen dan terintegrasi.

## Testing Strategy

### Unit Testing

- [ ] Config tests.
- [ ] User service tests.
- [ ] Auth service tests.
- [ ] Password hasher tests.
- [ ] JWT issuer tests.
- [ ] Middleware tests.

### Integration Testing

- [ ] PostgreSQL connection.
- [ ] User repository.
- [ ] Auth repository.
- [ ] Database transaction.
- [ ] Migration.
- [ ] Refresh token rotation.

### HTTP Testing

- [ ] Create user.
- [ ] Login.
- [ ] Refresh token.
- [ ] Logout.
- [ ] Protected endpoint.
- [ ] Unauthorized response.
- [ ] Forbidden response.

### End-to-End Testing

Alur:

```text
Create User
    ↓
Login
    ↓
Receive JWT
    ↓
Access Protected Endpoint
    ↓
Refresh Token
    ↓
Logout
    ↓
Refresh Token Rejected
```

## Commands

```bash
go test ./...
```

```bash
go test -race ./...
```

```bash
go vet ./...
```

## Completion Criteria

- [ ] Unit tests pass.
- [ ] Integration tests pass.
- [ ] HTTP tests pass.
- [ ] Race detector tidak menemukan masalah.
- [ ] go vet berhasil.

---

# PHASE 11 — SEEDER & CLI

## Objective

Membangun command-line tools untuk administrasi aplikasi.

## Folder Structure

```text
cmd/
├── api/
│   └── main.go
├── cli/
│   └── main.go
└── seed/
    └── main.go
```

## Tasks

- [ ] Create CLI entry point.
- [ ] Create seeder.
- [ ] Create initial admin account.
- [ ] Implement idempotent seeding.
- [ ] Add configuration validation command.
- [ ] Add database health command.

Command:

```bash
go run ./cmd/seed
```

## Completion Criteria

- [ ] Seeder dapat dijalankan.
- [ ] Admin berhasil dibuat.
- [ ] Tidak ada duplikasi admin.
- [ ] Password admin di-hash.
- [ ] Seeder menggunakan konfigurasi aplikasi.

---

# PHASE 12 — PRODUCTION READINESS

## Objective

Mempersiapkan aplikasi untuk deployment production.

## Tasks

### Application

- [ ] Graceful shutdown.
- [ ] Structured logging.
- [ ] Request ID.
- [ ] Centralized error handling.
- [ ] Panic recovery.
- [ ] Configuration validation.

### Security

- [ ] JWT secret management.
- [ ] Password hashing.
- [ ] Rate limiting.
- [ ] CORS.
- [ ] Security headers.
- [ ] Input validation.
- [ ] SQL injection protection.
- [ ] Refresh token rotation.
- [ ] Secret tidak tersimpan di Git.

### Database

- [ ] Connection pooling.
- [ ] Migration automation.
- [ ] Database backup.
- [ ] Database monitoring.
- [ ] Index review.

### Deployment

- [ ] Dockerfile.
- [ ] Docker Compose.
- [ ] Production environment.
- [ ] CI/CD.
- [ ] Health checks.
- [ ] Application logging.
- [ ] Monitoring.

## Completion Criteria

- [ ] Aplikasi berjalan di production environment.
- [ ] Graceful shutdown berjalan.
- [ ] Database dapat diakses.
- [ ] Migration berjalan.
- [ ] Logging tersedia.
- [ ] Security requirements terpenuhi.

---

# 6. Development Rules

Aturan yang harus diikuti selama pengembangan.

## 6.1 Coding Rules

1. Gunakan Go idiomatic code.
2. Gunakan context.Context untuk operasi I/O dan service yang membutuhkan pembatalan.
3. Hindari global mutable state.
4. Hindari dependency yang tidak diperlukan.
5. Gunakan interface berdasarkan kebutuhan consumer.
6. Hindari interface yang terlalu besar.
7. Gunakan error wrapping.
8. Pisahkan business logic dan infrastructure.
9. Jangan expose database model ke HTTP response.
10. Jangan menyimpan password plaintext.

## 6.2 Architecture Rules

1. Domain tidak bergantung pada GORM.
2. Domain tidak bergantung pada Gin.
3. Service bergantung pada interface.
4. Repository implementation berada di Infrastructure.
5. Handler tidak mengandung business logic.
6. Bootstrap mengatur dependency injection.
7. Module memiliki tanggung jawab yang jelas.
8. Shared hanya berisi komponen yang benar-benar digunakan lintas module.

## 6.3 Development Workflow

Setiap komponen dikembangkan dengan urutan:

```text
Understand
    ↓
Design
    ↓
Define Contract
    ↓
Implement
    ↓
Test
    ↓
Review
    ↓
Refactor
    ↓
Complete
```

---

# 7. Code Review Checklist

Gunakan checklist berikut untuk setiap Pull Request atau perubahan kode.

### Code Quality

- [ ] Naming jelas.
- [ ] Function memiliki tanggung jawab spesifik.
- [ ] Tidak ada duplikasi kode yang tidak perlu.
- [ ] Error handling benar.
- [ ] Tidak ada hardcoded secret.
- [ ] Tidak ada unused code.

### Architecture

- [ ] Dependency direction benar.
- [ ] Business logic tidak bergantung pada framework.
- [ ] Interface digunakan sesuai kebutuhan.
- [ ] Tidak ada circular dependency.
- [ ] Tidak ada duplikasi tanggung jawab.

### Security

- [ ] Password di-hash.
- [ ] JWT divalidasi.
- [ ] Authorization diterapkan.
- [ ] Input divalidasi.
- [ ] Error tidak membocorkan informasi sensitif.

### Testing

- [ ] Unit test tersedia.
- [ ] Integration test tersedia jika diperlukan.
- [ ] Edge cases diuji.
- [ ] go test berhasil.
- [ ] go vet berhasil.

---

# 8. Learning Method

Metode belajar selama pembangunan project.

Setiap fase harus melalui enam tahap:

1. **Understand:** Memahami fungsi dan tanggung jawab komponen.
2. **Design:** Merancang struktur dan dependency.
3. **Implement:** Menulis kode secara manual.
4. **Test:** Menguji implementasi.
5. **Review:** Melakukan code review.
6. **Refactor:** Memperbaiki kualitas kode.

Jangan melanjutkan ke fase berikutnya jika kriteria kelulusan belum terpenuhi.

---

# 9. Progress Tracker

| Fase                     | Status      | Completion Date |
| ------------------------ | ----------- | --------------- |
| 01. Foundation           | Not Started | -               |
| 02. Configuration        | Not Started | -               |
| 03. Database Connection  | Not Started | -               |
| 04. Database Migration   | Not Started | -               |
| 05. Shared Components    | Not Started | -               |
| 06. Users Module         | Not Started | -               |
| 07. Authentication       | Not Started | -               |
| 08. Middleware           | Not Started | -               |
| 09. Router & Swagger     | Not Started | -               |
| 10. Testing              | Not Started | -               |
| 11. Seeder & CLI         | Not Started | -               |
| 12. Production Readiness | Not Started | -               |

Status yang digunakan:

- Not Started
- In Progress
- In Review
- Completed
- Blocked

---

# 10. Final Project Goals

Setelah seluruh fase selesai, aplikasi harus memiliki kemampuan:

- REST API menggunakan Go.
- PostgreSQL integration.
- SQL migration management.
- Modular architecture.
- Users management.
- Authentication menggunakan JWT.
- Refresh token rotation.
- Role-based authorization.
- Centralized error handling.
- Standardized API response.
- Swagger documentation.
- Unit testing.
- Integration testing.
- CLI dan seeder.
- Production deployment readiness.

**Prinsip utama:**

> Build incrementally. Understand every component. Write your own code. Test every implementation. Refactor continuously.

---

# 11. Starting Point

Mulai dari:

**PHASE 01 — FOUNDATION & PROJECT SETUP**

Tugas pertama:

1. Periksa Go version.
2. Buat project directory.
3. Inisialisasi Go Module.
4. Buat struktur folder awal.
5. Implementasikan main.go.
6. Implementasikan bootstrap.go.
7. Implementasikan router.go.
8. Buat GET /health.
9. Jalankan aplikasi.
10. Lakukan code review.

Jangan mengimplementasikan database, migration, Users, atau JWT sebelum fondasi aplikasi berhasil.

**Target pembelajaran:** Mampu membangun backend Go secara mandiri, memahami arsitekturnya, dan mampu mempertahankan kualitas kode ketika aplikasi berkembang.
