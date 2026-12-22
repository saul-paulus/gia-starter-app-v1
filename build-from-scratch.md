# Review Struktur Folder & Panduan Menulis Ulang Projek dari Nol

Dokumen ini ditulis dari sudut pandang instruktur Go (10+ tahun) untuk Anda yang ingin **menulis ulang seluruh kode secara manual**, mengikuti struktur folder proyek ini, dari koneksi database sampai API berjalan lengkap dengan JWT, CRUD, tes, dan Swagger.

> **Prinsip utama:** Anda menulis sendiri. Dokumen ini hanya memberi **urutan, batas tanggung jawab tiap folder, kontrak yang harus dipenuhi, dan cara memverifikasi tiap langkah**. Tidak ada paste kode siap pakai.

---

## Bagian A — Review Struktur Folder Saat Ini

### A.1 Yang sudah baik (wajib dipertahankan saat menulis ulang)

```text
cmd/                          # Entry point tipis (api, seed, cli)
internal/
  bootstrap/                  # Composition root: urutan inisialisasi & fail-fast
  delivery/http/              # Router + wiring middleware, BUKAN logika bisnis
  infrastructure/             # Adapter teknis lintas modul (config, db, logger, ratelimit, authorization)
  modules/                    # Bounded context: users, auth
    <module>/
      domain/                 # Entity murni + invariant (Go standar, no framework)
      dto/                    # Request/response + binding + example Swagger
      ports/                  # Interface + sentinel ErrNotFound
      services/               # Use case, bergantung HANYA pada domain/dto/ports
      infrastructure/         # Adapter khusus modul (persistence, security)
      http/                   # Handler Gin + anotasi Swagger
      module.go               # DI manual + Register(...)
  shared/                     # Cross-cutting: errors, httpx, response, middleware, auth, constant
migrations/                   # SQL eksplisit + sql-migrate
configs/                      # Default YAML
docs/                         # Swagger hasil generate
Makefile, dbconfig.yml        # Tooling
```

**Kenapa struktur ini benar:**
1. **`cmd/` vs `internal/`** — `internal/` tidak bisa diimpor dari luar modul Go; ini batas arsitektur yang dijamin compiler, bukan sekadar konvensi.
2. **Dependency inward terlihat dari pohon folder** — `domain` → tidak mengimpor apa pun dari proyek; `services` → `ports`; `infrastructure` → `ports` + driver. Panah ketergantungan selalu mengarah ke dalam.
3. **Satu bounded context = satu folder mandiri** — mudah dihapus/diganti tanpa menyentuh modul lain.
4. **Adapter dibagi dua level**: `internal/infrastructure/` untuk teknis bersama (DB, config), `internal/modules/<m>/infrastructure/` untuk teknis milik konteks (JWT issuer, refresh token store).
5. **Tes berdampingan dengan layer yang diuji** (`*_test.go` di tiap paket) dan tidak butuh Postgres live (sqlmock + mock ports).
6. **`ports.ErrNotFound`** — batas error yang bersih; `services` tidak pernah mengimpor `gorm`.

### A.2 Yang perlu Anda perbaiki / tidak perlu ditiru saat menulis ulang

| # | Temuan di kode saat ini | Keputusan untuk rebuild |
| :- | :-- | :-- |
| 1 | `internal/modules/*/repositories/` hanya berisi *type alias* + mocks; `ports/` sudah punya interface yang sama | **Lewati lapisan alias ini.** Cukup `ports` + `infrastructure/persistence` + `repositories/mocks` (atau taruh mock di `ports/mocks`). Alias hanya ada untuk kompatibilitas mundur. |
| 2 | `internal/cli/` menghasilkan scaffold layout lama (`Register(r *gin.RouterGroup)`), bertabrakan dengan modul nyata | **Jangan buat generator CLI di awal.** Tulis 1 modul manual dulu sampai paham polanya; generator dibuat terakhir (atau tidak perlu). |
| 3 | `internal/shared/domain/model/base.go` (`BaseModel`) tidak dipakai model GORM yang ada | **Pilih satu:** pakai `BaseModel` di semua model, atau hapus folder ini. Jangan menyimpan kode mati. |
| 4 | Dua jalur error: `httpx.WriteError` (langsung) **dan** `middleware.ErrorHandler` (`c.Error`) | **Tentukan satu jalur kanonik:** handler memanggil `httpx.WriteError`. `ErrorHandler` cukup untuk `gin.Recovery()`/logging panic. Juga gunakan `errors.As`, bukan type assertion, agar `*AppError` yang di-`fmt.Errorf("%w")` tetap terpetakan. |
| 5 | `config.GlobalConfig`, `database.DB` adalah global package-level | **Injeksikan eksplisit** `*gorm.DB` & `*config.Config` ke `SetupRouter` / `NewModule` (pola itu sudah dipakai). Global menyembunyikan dependensi dan menyulitkan tes. |
| 6 | `shared/middleware/auth_middleware.go` mengimpor `github.com/golang-jwt/jwt/v5` langsung | Lebih rapi: `middleware.Authenticate` menerima **port** `AccessTokenParser` + `RevocationChecker`, sehingga `shared/middleware` tidak tahu format JWT. JWT tetap milik `modules/auth/infrastructure/security`. |
| 7 | `users/infrastructure/persistence/user_model.go` dan `auth/infrastructure/persistence/account_model.go` memetakan tabel `users` yang sama | Wajar dalam *shared-database modular monolith* (tiap konteks punya model baca sendiri), tapi sadari ini disengaja, bukan duplikasi tak sengaja. Saat belajar, boleh mulai dengan satu model lalu pisahkan saat modul auth muncul. |
| 8 | `router.Run()` tanpa graceful shutdown | Gunakan `http.Server` + `signal.NotifyContext` di `bootstrap` sejak awal (menghindari koneksi terputus saat restart). |
| 9 | `.air.toml` & `storage/logs/*.log` masuk `.gitignore` | Clone bersih perlu `air init`; direktori log dibuat saat runtime. Jangan commit artifact. |

### A.3 Aturan yang tidak boleh dilanggar

- `domain` & `services` **dilarang** mengimpor `gin`, `gorm`, `jwt`, `bcrypt`.
- Setiap method repo/service menerima `ctx context.Context` dan meneruskan ke `db.WithContext(ctx)`.
- Adapter menerjemahkan `gorm.ErrRecordNotFound` / `RowsAffected == 0` → `ports.ErrNotFound`.
- Response selalu lewat `response.ApiSuccessResponse` / `response.ApiErrorResponse`; error lewat `httpx.WriteError`.
- Pattern migrasi: `YYYYMMDDHHMMSS-nama.sql`, `-- +migrate Up/Down`, `-- +migrate StatementBegin/End`.
- Anotasi Swagger **harus doc comment tepat di atas deklarasi handler**, bukan komentar di dalam fungsi.

---

## Bagian B — Urutan Menulis dari Nol (Incremental, Tiap Langkah Bisa Dijalankan)

> **Cara belajar:** kerjakan berurutan. Selesaikan **Checkpoint** di akhir tiap fase sebelum lanjut. Jangan menulis semua folder sekaligus — itu yang membuat pemula tersesat.

### Fase 0 — Fondasi Proyek & Konfigurasi

**Buat:**
1. `go mod init gia-starter-app-V1`, lalu install dependensi inti: Gin, GORM + driver postgres, Viper, `golang-jwt/jwt/v5`, `golang.org/x/crypto/bcrypt`, Zap, `jackc/pgx/v5` (untuk `pgconn.PgError`), `testify`, `go-sqlmock`. Tool CLI terpisah: `sql-migrate`, `swag`.
2. Kerangka direktori kosong (lihat A.1), **tanpa `internal/cli` dan tanpa alias `repositories/`**.
3. `configs/config.yaml` (default: `app.port: 8081`, `app.env: development`, `auth.token_ttl_minutes: 60`, `refresh_token_ttl_minutes: 10080`, `login_rate_limit: 10`, `login_rate_window_seconds: 60`).
4. `.env.example` + `.env` (gitignored): `DB_*`, `JWT_SECRET` (>= 32 byte), `APP_*`, `SEED_*`. **Jangan pernah commit `.env` atau password.**
5. `dbconfig.yml` dengan `${DB_*}` dan `Makefile` yang memuat `.env` sebelum `sql-migrate`.
6. `internal/infrastructure/config/config.go`: struct `Config`, baca YAML → merge `.env` → override env var → validasi fail-fast (port 1–65535, `JWT_SECRET` >= 32 byte, TTL & rate limit > 0). **Tanpa global variable.**
7. `internal/infrastructure/logger/zap.go` + `cmd/api/main.go` yang saat ini hanya memanggil `bootstrap.InitApp()`.

**Konsep kunci:** *composition root*, 12-factor config, fail-fast saat startup (bukan saat request pertama).

**Checkpoint:**
```bash
go test ./...                    # belum ada test, harus build sukses
# Jalankan sementara fungsi LoadConfig di main untuk memastikan nilai terbaca
```

---

### Fase 1 — Koneksi Database & Migrasi Pertama

**Buat:**
1. Database: `createdb gin_app_db` (pastikan user & `sslmode` sesuai `.env`).
2. `internal/infrastructure/database/postgres.go`: `InitDB(cfg *config.DatabaseConfig) (*gorm.DB, error)` — bangun DSN, `gorm.Open`, lalu **`sqlDB, _ := db.DB(); sqlDB.Ping()`** supaya error koneksi terdeteksi saat startup, bukan saat query pertama. Kembalikan `*gorm.DB`, **jangan simpan di variabel global**.
3. `migrations/20261223000001-users.sql` — tabel `users` sesuai DB nyata:
   `id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY`, `username VARCHAR(100) UNIQUE`, `email VARCHAR(255) UNIQUE`, `password TEXT`, `id_role INT DEFAULT 2`, `is_active BOOL DEFAULT TRUE`, `created_at`, `updated_at`, `deleted_at TIMESTAMP NULL`. Sertakan `-- +migrate Down: DROP TABLE users;`.
4. `internal/bootstrap/bootstrap.go`: urutan = logger → LoadConfig → validasi → InitDB → (belum ada router, sementara print "DB OK") → graceful shutdown nanti.

**Konsep kunci:** koneksi adalah *resource*, bukan *singleton global*; migrasi versi adalah satu-satunya sumber kebenaran skema (jangan `AutoMigrate` di aplikasi).

**Checkpoint:**
```bash
make migrate-status && make migrate-up
psql -d gin_app_db -c '\d users'
go run ./cmd/api            # muncul log koneksi berhasil
```

---

### Fase 2 — Kontrak HTTP Bersama & Health Check

**Buat (urutan ini penting):**
1. `internal/shared/errors/errors.go`: `AppError{Status, Code, Message}`, sentinel `ErrNotFound`, `ErrUnauthorized`, `ErrBadRequest`, `ErrForbidden`, `ErrInternal`, `NewAppError(...)`.
2. `internal/shared/response/response.go`: `Response{Success, ResponseCode, Message, Data, Error, Meta}`, `ApiSuccessResponse`, `ApiErrorResponse`.
3. `internal/shared/httpx/error_mapper.go`: `WriteError(c, err)` dengan `errors.As(err, &appErr)`; semua error tak dikenal → `500 INTERNAL` (jangan bocorkan detail DB).
4. `internal/shared/middleware/error_handler.go`: `gin.Recovery()`/penanganan panic + logging; bukan pengganti `WriteError`.
5. `internal/shared/constant/role.go`: `RoleAdmin = 1`, `RoleUser = 2`.
6. `internal/delivery/http/router.go`: `SetupRouter(r, db, cfg)` → `NoRoute` (404 JSON), `NoMethod` (405 JSON), `v1 := r.Group("/api/v1")`, `v1.GET("/health", ...)` mengembalikan `ApiSuccessResponse(200, "Health check OK", gin.H{"status": "UP OK"})`.

**Checkpoint:**
```bash
go run ./cmd/api
curl -i localhost:8081/api/v1/health        # 200, success:true
curl -i localhost:8081/api/v1/nope          # 404 JSON, bukan HTML 404 default Gin
```

---

### Fase 3 — Vertical Slice Pertama: `POST /users` (Create User / Registrasi)

> **Ini latihan paling penting.** Selesaikan satu *slice* dari bawah ke atas sebelum menyentuh JWT. Anda akan merasakan manfaat `ports` saat menulis tes tanpa database.

**Buat berurutan di `internal/modules/users/`:**

| Urutan | File | Tanggung jawab (spesifikasi, bukan kode) |
| :- | :-- | :-- |
| 1 | `domain/user.go` | Entity `User` + `NewUser(...)`: trim, validasi panjang username/email, format email, hash disimpan sebagai `PasswordHash`, `RoleID`, `IsActive`. **Pure Go.** |
| 2 | `ports/repository.go` | `var ErrNotFound = errors.New(...)` + interface: mulai hanya `Create(ctx, domain.User) error` & `FindByEmail(ctx, email) (*domain.User, error)` |
| 3 | `ports/password_hasher.go` | `Hash(plain string) (string, error)`, `Compare(hash, plain string) error` |
| 4 | `infrastructure/persistence/user_model.go` | `UserModel` dengan `TableName() = "users"`, `gorm.DeletedAt`, mapper `ToDomain`/`ToPersistence` |
| 5 | `infrastructure/persistence/gorm_repository.go` | Implementasi port: `WithContext(ctx)`, mapping `gorm.ErrRecordNotFound → ports.ErrNotFound`, biarkan error PG `23505` naik untuk ditangani service |
| 6 | `infrastructure/security/bcrypt_hasher.go` | Implementasi `PasswordHasher` dengan bcrypt |
| 7 | `dto/user_request.go`, `dto/user_response.go` | Request: `binding:"required,..."`, `example:` untuk Swagger. **Response: TIDAK ADA field `password`** |
| 8 | `services/user_service.go` | `Create`: cek duplikat email (atau tangkap `pgconn.PgError{Code:"23505"}` → `409 EMAIL_EXISTS`), hash password, panggil repo, kembalikan `*dto.UserResponse` |
| 9 | `http/users_handler.go` | `ShouldBindJSON` → panggil service → `httpx.WriteError` / `ApiSuccessResponse(201, ...)` + anotasi Swagger lengkap di doc comment |
| 10 | `module.go` | `NewModule(db)` → rakit repo, hasher, service, handler (DI manual); `Register(r, authenticate, adminOnly)` mendaftar `POST /users` publik |
| 11 | `internal/delivery/http/router.go` | Panggil `users.NewModule(db).Register(v1, ...)` |

**Checkpoint:**
```bash
curl -i -X POST localhost:8081/api/v1/users \
  -H 'Content-Type: application/json' \
  -d '{"username":"saul","email":"saul@mail.com","password":"rahasia12345"}'
# 201, response tanpa password
# Ulangi email yang sama -> 409 EMAIL_EXISTS
# Body invalid -> 400 VALIDATION_ERROR
psql -d gin_app_db -c 'SELECT id, username, email, left(password,7), id_role, is_active FROM users;'
# password harus diawali $2a$/$2b$, bukan plaintext
```

---

### Fase 4 — JWT, Login, Refresh & Revocation (Vertical Slice Kedua)

**Urutan membangun (jangan lompat ke handler):**

1. **Migrasi** `migrations/20261223000002-auth_tokens.sql`:
   - `refresh_tokens(id, user_id FK → users ON DELETE CASCADE, token_hash VARCHAR(64) UNIQUE, expires_at, revoked_at, created_at)`
   - `revoked_access_tokens(jti VARCHAR(64) PK, user_id, expires_at, revoked_at)`
   - **Simpan SHA-256 hash** refresh token, bukan token mentah.
2. **`internal/shared/auth/claims.go`**: `Claims` embedding `jwt.RegisteredClaims` + `Role int`, konstanta `TokenIssuer`, `TokenAudience`, context keys.
3. **`internal/modules/auth/domain/`**: `AuthAccount` (hanya field yang dibutuhkan login) & `RefreshToken`.
4. **`internal/modules/auth/ports/`** — definisikan **semua** interface sebelum implementasi:
   - `AuthRepository` + `ErrNotFound`, `TokenIssuer`, `AccessTokenParser`, `PasswordVerifier`, `RefreshTokenStore`, `RefreshTokenGenerator`, `AccessTokenRevocationStore`, `Clock` (`Now() time.Time` — kunci untuk tes deterministik).
5. **`internal/modules/auth/infrastructure/security/`**:
   - `JWTIssuer`: HS256, `sub=userID`, `role`, `jti` (UUID/random), `iss`, `aud`, `exp`;
   - `JWTParser`: validasi method HS256 + issuer + audience + exp wajib (lindungi dari `alg:none` & token tanpa expiry);
   - `BcryptVerifier`, `RandomRefreshTokenGenerator` (raw token acak + hash SHA-256), `SystemClock`.
6. **`internal/modules/auth/infrastructure/persistence/`**: `GormAuthRepository` (baca `users` where `email`), `GormRefreshTokenStore`, `GormAccessTokenRevocationStore` — semua `WithContext`, mapping `ports.ErrNotFound`.
7. **`internal/modules/auth/dto/`**: `LoginRequest`, `LoginResponse{access_token, refresh_token, token_type, expires_in}`, `RefreshRequest`, `LogoutRequest`.
8. **`internal/modules/auth/services/auth_service.go`**:
   - `Login`: normalisasi email → cari akun → cek `is_active` → `Compare` bcrypt → *issueSession* (terbitkan access token + simpan hash refresh token) → **kembalikan `401 INVALID_CREDENTIALS` yang sama untuk email tak ditemukan maupun password salah** (anti user enumeration).
   - `Refresh`: hash token → cek ada/belum expired/belum revoked → **rotasi atomik dalam transaksi** (revoke lama + insert baru) → terbitkan access token baru. Token lama tak boleh dipakai ulang (*replay protection*).
   - `Logout`: revoke refresh token + simpan `jti` access token ke `revoked_access_tokens`.
9. **`internal/modules/auth/http/auth_handler.go`**: `POST /auth/login`, `POST /auth/refresh`, `POST /auth/logout` + Swagger.
10. **`internal/shared/middleware/auth_middleware.go`** & **`internal/infrastructure/authorization/gorm_authorizer.go`**:
    - `Authenticate`: ekstrak `Bearer`, parse via **port parser** (jangan import `jwt/v5` di middleware), cek `IsRevoked(jti)`, set `userID`/`role`/`jti` ke context;
    - `RequireRoles`: **re-check `is_active` + `id_role` ke DB tiap request** (token yang masih valid tak boleh tetap berhak setelah user dinonaktifkan).
11. **`internal/modules/auth/module.go`** + daftarkan di `router.go`.

**Konsep kunci:** stateless access token + stateful session/revocation, `jti` sebagai kunci cabut, hash token di DB, rotasi atomik, anti-enumeration.

**Checkpoint:**
```bash
TOKEN=$(curl -s -X POST localhost:8081/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"saul@mail.com","password":"rahasia12345"}' | jq -r '.data.access_token')
# Token terlihat seperti xxxxx.yyyyy.zzzz (3 bagian)
# Decode payload JWT di jwt.io: ada sub, role, jti, iss, aud, exp
# Setelah Fase 5 ada endpoint admin; dengan token admin:
curl -i localhost:8081/api/v1/users -H "Authorization: Bearer $ADMIN_TOKEN"          # 200
curl -i -X POST localhost:8081/api/v1/auth/logout -H "Authorization: Bearer $ADMIN_TOKEN"
curl -i localhost:8081/api/v1/users -H "Authorization: Bearer $ADMIN_TOKEN"          # 401 token has been revoked
```

---

### Fase 5 — Lengkapi Admin CRUD `users` + Role Guard

**Tambahkan ke modul `users` (yang sudah ada):**
1. `ports/repository.go`: `FindByID`, `FindAll`, `Update`, `Delete`.
2. `infrastructure/persistence/gorm_repository.go`:
   - `FindAll` hanya memfilter `deleted_at IS NULL` (**termasuk `is_active=false`** — dokumentasikan demikian);
   - `Update` **wajib mengisi `updated_at`** (jika tidak, response kembali `0001-01-01T00:00:00Z`);
   - `Delete` = soft-delete via `gorm.DeletedAt`, `RowsAffected == 0 → ports.ErrNotFound`.
3. `dto/update_user_request.go`: semua field pointer `*T` (partial update) + `binding:"omitempty,..."`; **body JSON tetap wajib (minimal `{}`)**.
4. `services/user_service.go`: `Get`, `List`, `Update`, `Delete` + guard **admin tidak boleh menonaktifkan/menghapus akunnya sendiri** (403).
5. `http/users_handler.go`: `parseID(c)` (`ParseUint`, tolak `0` → `400 VALIDATION_ERROR`), 5 handler dengan anotasi Swagger.
6. `module.go`: pisahkan group publik (`POST /users`) dan admin (`r.Group("/users", authenticate, adminOnly)` untuk `GET`, `GET /:id`, `PUT /:id`, `DELETE /:id`).

**Checkpoint:**
```bash
# Tanpa token -> 401; token user biasa -> 403; token admin -> 200
curl -i localhost:8081/api/v1/users               # 200, array tanpa password
curl -i -X PUT localhost:8081/api/v1/users/1 -H "Authorization: Bearer $ADMIN" \
  -H 'Content-Type: application/json' -d '{}'     # 200, updated_at terisi
curl -i -X DELETE localhost:8081/api/v1/users/<id> -H "Authorization: Bearer $ADMIN"  # 200
curl -i localhost:8081/api/v1/users/<id> -H "Authorization: Bearer $ADMIN"            # 404
```

---

### Fase 6 — Hardening, Seeding & Graceful Shutdown

**Buat berurutan:**
1. `internal/infrastructure/ratelimit/memory_limiter.go` (fixed-window, `sync.Mutex`, `Allow(ctx, key) (bool, time.Duration, error)`) + `internal/shared/middleware/rate_limit.go` — kunci **`c.RemoteIP()`** (jangan `X-Forwarded-For`, mudah dipalsukan), balas `429 RATE_LIMIT_EXCEEDED` + header `Retry-After`. Pasang pada `/auth/login` & `/auth/refresh`.
2. **Swagger gating** di `router.go`: `SWAGGER_ENABLED=false` menghapus route; di `production` `/swagger/*any` butuh `authenticate, adminOnly`.
3. `internal/seeder/user_seeder.go` + `cmd/seed/main.go`: admin **env-driven** (`SEED_ADMIN_*`), validasi email/password (12–72 byte), **skip otomatis di production** kecuali `ALLOW_ADMIN_SEED=true`. Tanpa kredensial hardcode.
4. `internal/bootstrap/bootstrap.go`: tambahkan `http.Server{Addr, Handler, ReadHeaderTimeout, ...}` + `signal.NotifyContext` → `Shutdown(ctx)` saat SIGINT/SIGTERM; tutup `sqlDB` juga.

**Checkpoint:**
```bash
make seed
# 11x login salah berturut-turut -> ke-11 = 429 + Retry-After
# LOGIN_RATE_LIMIT=2 JWT_SECRET='...' go run ./cmd/api -> 3x percobaan -> 429
# GET /swagger/index.html di development -> 200; SWAGGER_ENABLED=false -> 404
```

---

### Fase 7 — Tes & Dokumentasi API

**Tes (tanpa Postgres live):**
| Paket | Strategi |
| :-- | :-- |
| `infrastructure/config` | Load YAML + env override + invalid config → error |
| `infrastructure/ratelimit` | Allow/block/reset window (bisa injeksi `now func() time.Time`) |
| `modules/*/services` | Mock `ports` (struct dengan `...Func` per method): sukses, `ports.ErrNotFound` → 404, conflict `23505` → 409, guard self-deactivate → 403 |
| `modules/*/infrastructure/persistence` | `sqlmock`: verifikasi SQL, argumen, `ports.ErrNotFound`, `updated_at` |
| `modules/*/http` + `delivery/http` | `gin.TestMode` + `httptest`: binding 400, auth 401/403, response 200/201 |

**Dokumentasi:**
1. `~/go/bin/swag init -g cmd/api/main.go --output docs` → cek `docs/swagger.json` berisi semua path + `security: [{"BearerAuth": []}]` pada endpoint admin.
2. `README.md`: diagram arsitektur, struktur folder, setup (`.env`, `make migrate-up`, `make seed`), tabel endpoint + request/response + error codes, tabel config, testing, tautan ke `use-flow.md` / `use-flow.en.md`.
3. Uji manual end-to-end terhadap DB nyata: registrasi → login → akses admin → CRUD → logout → refresh → 429.

**Checkpoint akhir:**
```bash
gofmt -l .                 # kosong
go vet ./...               # bersih
go test -count=1 ./...     # semua lulus
make migrate-status        # semua migrasi applied
```

---

### Fase 8 — Latihan Mandiri Berikutnya

Setelah seluruh alur di atas bisa Anda tulis sendiri tanpa melihat kode lama, tambahkan modul `product` mengikuti **[use-flow.md](use-flow.md)** / **[use-flow.en.md](use-flow.en.md)**. Ini menguji apakah pemisahan `domain/ports/services/infrastructure/http` benar-benar sudah Anda pahami.

---

## Checklist Ringkas Per Fase

- [ ] **F0**: `go.mod`, skeleton folder, config + fail-fast, logger, `.env.example`, `Makefile`
- [ ] **F1**: `InitDB` + `Ping`, migrasi `users`, `make migrate-up` ✅
- [ ] **F2**: `AppError`, `Response`, `httpx.WriteError`, router + `/health` + 404/405 JSON ✅
- [ ] **F3**: `users` domain → ports → persistence/security → dto → service → handler → `module.go`, `POST /users` ✅
- [ ] **F4**: migrasi token, `shared/auth`, `auth/ports`, JWT issuer/parser, stores, service, handler, middleware auth + role guard, login/refresh/logout ✅
- [ ] **F5**: `Get/List/Update/Delete` + guard + route admin ✅
- [ ] **F6**: rate limit, Swagger gating, seeder env-driven, graceful shutdown ✅
- [ ] **F7**: tes per layer, `swag init`, README, uji manual end-to-end ✅
- [ ] **F8**: modul baru (`product`) tanpa bantuan ✅

## Kesalahan Umum yang Harus Dihindari

1. Memulai dari `handler` lalu menaruh query SQL di dalamnya → sulit diuji, melanggar *dependency inward*.
2. Memakai `make make-module` sebagai titik awal → layout-nya tidak cocok dengan arsitektur ini.
3. `AutoMigrate` di runtime → skema tidak terkontrol; pakai migrasi SQL versi.
4. Menyimpan password plaintext atau refresh token mentah di DB.
5. Mengimpor `gorm` / `gin` di `domain` atau `services`.
6. Lupa `db.WithContext(ctx)` dan `updated_at` saat update.
7. Mencampur `c.Error()` + `httpx.WriteError` untuk error yang sama.
8. Meletakkan anotasi `@Router` di dalam body fungsi → Swagger tidak membacanya.
9. Menganggap `GET /users` hanya mengembalikan user aktif; filter yang benar adalah `deleted_at IS NULL`.
10. Mengira body `PUT` opsional; yang benar: body JSON wajib (`{}`), tiap *field* di dalamnya opsional.
