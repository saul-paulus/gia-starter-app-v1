# Panduan Menambah Module Baru (Contoh: `product`)

[🇬🇧 English Version](use-flow.en.md)

Dokumen ini adalah **alur kerja standar** untuk menambahkan module baru di *GIA Starter App* agar konsisten dengan arsitektur **Modular Clean Architecture (Ports & Adapters)** yang sudah dipakai `users` dan `auth`, hingga API-nya terdokumentasi lengkap di Swagger dan README.

> [!IMPORTANT]
> Perintah `make make-module name=product` **hanya menghasilkan scaffold lama** (`Register(r *gin.RouterGroup)`, tanpa `ports/`, `infrastructure/`, dan mapper). Gunakan panduan ini sebagai acuan agar module baru sesuai standar proyek, bukan scaffold tersebut apa adanya. Lihat juga catatan di `README.md` bagian *CLI Module Generator*.

---

## 0. Aturan yang harus dipatuhi

| Aturan | Detail |
| :-- | :-- |
| **Dependency inward** | `domain` = Go murni (tanpa Gin/GORM/JWT/bcrypt). `services` hanya bergantung pada `domain`, `dto`, dan `ports` — **tidak boleh mengimpor `gorm.io/gorm` atau `github.com/gin-gonic/gin`**. |
| **Error boundary** | Adapter GORM menerjemahkan `gorm.ErrRecordNotFound` / `RowsAffected == 0` ke `ports.ErrNotFound`. Service mengembalikan `*appErrors.AppError`; handler memanggil `httpx.WriteError(c, err)`. |
| **Response konsisten** | Sukses: `response.ApiSuccessResponse(status, message, data)`. Error: `response.ApiErrorResponse` (format `{"success":false,"response_code":...,"message":"...","error":{"code":"..."}}`). |
| **Context** | Setiap method repository/service menerima `ctx context.Context` dan meneruskannya ke `db.WithContext(ctx)`. |
| **Keamanan** | Endpoint tulis/manajemen dipasang `authenticate` + `adminOnly`; endpoint baca publik boleh tanpa auth. Admin re-check status/role ke DB tiap request. |
| **DI manual** | Tidak ada framework DI; semua kabel dirakit di `module.go` lalu didaftarkan di `internal/delivery/http/router.go`. |
| **Soft delete** | Kolom `deleted_at` dipetakan `gorm.DeletedAt` di model GORM. |

---

## 1. Rancang kontrak API & skema database

Contoh modul `product`:

| Method | Endpoint | Akses | Deskripsi |
| :-- | :-- | :-- | :-- |
| `GET` | `/api/v1/products` | Publik | Daftar produk belum dihapus |
| `GET` | `/api/v1/products/:id` | Publik | Detail produk |
| `POST` | `/api/v1/products` | Admin | Buat produk |
| `PUT` | `/api/v1/products/:id` | Admin | Update sebagian field |
| `DELETE` | `/api/v1/products/:id` | Admin | Soft-delete (`deleted_at`) |

Skema tabel `products` mengikuti kolom nyata gaya `users`:

```sql
id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY
name VARCHAR(150) NOT NULL
sku VARCHAR(64) NOT NULL UNIQUE
price NUMERIC(12,2) NOT NULL
stock INTEGER NOT NULL DEFAULT 0
is_active BOOLEAN DEFAULT TRUE
created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
deleted_at TIMESTAMP NULL
```

---

## 2. Buat migrasi & terapkan ke database

Buat file `migrations/20261223100000-products.sql` (format `YYYYMMDDHHMMSS-nama.sql`, atau `make migrate-new name=products`) dengan konvensi `-- +migrate Up/Down` dan `StatementBegin/End`:

```sql
-- +migrate Up
-- +migrate StatementBegin
CREATE TABLE products (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name VARCHAR(150) NOT NULL,
    sku VARCHAR(64) NOT NULL UNIQUE,
    price NUMERIC(12,2) NOT NULL,
    stock INTEGER NOT NULL DEFAULT 0,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL
);
-- +migrate StatementEnd

-- +migrate Down
-- +migrate StatementBegin
DROP TABLE products;
-- +migrate StatementEnd
```

Jalankan (Makefile sudah memuat `.env` otomatis):

```bash
make migrate-status
make migrate-up
```

> [!NOTE]
> `dbconfig.yml` memakai `${DB_USER}`, `${DB_PASSWORD}`, dll. dari environment shell; `make migrate-*` memuat `.env` sebelum memanggil `sql-migrate`. Verifikasi tabel dengan `psql` sebelum melanjutkan.

---

## 3. Struktur direktori module

Buat struktur berikut di `internal/modules/product/`:

```text
internal/modules/product/
├── domain/
│   └── product.go               # Entity murni + validasi invariant
├── dto/
│   ├── create_product.go        # Request POST + binding/swag example
│   ├── update_product.go        # Request PUT (pointer fields)
│   └── product_response.go      # Response publik + FromDomain
├── ports/
│   └── repository.go            # ErrNotFound + ProductRepository
├── infrastructure/
│   └── persistence/
│       ├── product_model.go     # GORM model + mapper ToDomain/ToPersistence
│       └── gorm_repository.go   # Implementasi ports.ProductRepository
├── services/
│   └── product_service.go       # Use cases + aturan bisnis
├── http/
│   └── products_handler.go      # Handler Gin + anotasi Swagger
├── repositories/
│   ├── product_repository.go    # Wrapper kompatibilitas (alias port)
│   └── mocks/
│       └── product_repository_mock.go
├── module.go                    # DI wiring + Register(...)
└── (tests di tiap layer, lihat Langkah 11)
```

---

## 4. Domain murni (`domain/product.go`)

Tidak ada import framework/DB. Ikuti pola `internal/modules/users/domain/user.go`:

```go
package domain

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

type Product struct {
	ID        uint
	Name      string
	SKU       string
	Price     float64
	Stock     int
	IsActive  bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

func NewProduct(id uint, name, sku string, price float64, stock int, isActive bool) (Product, error) {
	name = strings.TrimSpace(name)
	sku = strings.ToUpper(strings.TrimSpace(sku))
	if count := utf8.RuneCountInString(name); count < 3 || count > 150 {
		return Product{}, fmt.Errorf("name must contain between 3 and 150 characters")
	}
	if sku == "" || utf8.RuneCountInString(sku) > 64 {
		return Product{}, fmt.Errorf("sku must be between 1 and 64 characters")
	}
	if price < 0 || stock < 0 {
		return Product{}, fmt.Errorf("price and stock must not be negative")
	}
	return Product{ID: id, Name: name, SKU: sku, Price: price, Stock: stock, IsActive: isActive}, nil
}
```

---

## 5. Ports (`ports/repository.go`)

Sertakan **sentinel `ErrNotFound`** agar service tidak pernah mengimpor `gorm`:

```go
package ports

import (
	"context"
	"errors"

	"gia-starter-app-V1/internal/modules/product/domain"
)

var ErrNotFound = errors.New("product not found")

type ProductRepository interface {
	Create(ctx context.Context, product domain.Product) error
	FindByID(ctx context.Context, id uint) (*domain.Product, error)
	FindAll(ctx context.Context) ([]domain.Product, error)
	Update(ctx context.Context, product domain.Product) error
	Delete(ctx context.Context, id uint) error
}
```

---

## 6. DTO + mapper response (`dto/`)

Gunakan `binding` untuk validasi Gin dan `example:` untuk Swagger (pola `internal/modules/users/dto/`):

```go
// dto/create_product.go
package dto

// @Description Request body for POST /products
type CreateProduct struct {
	Name  string  `json:"name" binding:"required,min=3,max=150" example:"Mechanical Keyboard"`
	SKU   string  `json:"sku" binding:"required,max=64" example:"KBD-MECH-001"`
	Price float64 `json:"price" binding:"required,gt=0" example:"149.99"`
	Stock int     `json:"stock" binding:"gte=0" example:"25"`
}
```

```go
// dto/update_product.go
package dto

// @Description Request body for PUT /products/{id}; omitted fields are left unchanged.
type UpdateProduct struct {
	Name     *string  `json:"name" binding:"omitempty,min=3,max=150" example:"Mechanical Keyboard Pro"`
	SKU      *string  `json:"sku" binding:"omitempty,max=64" example:"KBD-MECH-002"`
	Price    *float64 `json:"price" binding:"omitempty,gt=0" example:"179.99"`
	Stock    *int     `json:"stock" binding:"omitempty,gte=0" example:"20"`
	IsActive *bool    `json:"is_active" example:"true"`
}
```

```go
// dto/product_response.go
package dto

import (
	"time"

	"gia-starter-app-V1/internal/modules/product/domain"
)

// ProductResponse is the public representation of a product.
type ProductResponse struct {
	ID        uint      `json:"id" example:"1"`
	Name      string    `json:"name" example:"Mechanical Keyboard"`
	SKU       string    `json:"sku" example:"KBD-MECH-001"`
	Price     float64   `json:"price" example:"149.99"`
	Stock     int       `json:"stock" example:"25"`
	IsActive  bool      `json:"is_active" example:"true"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func FromDomain(p domain.Product) ProductResponse {
	return ProductResponse{
		ID:        p.ID,
		Name:      p.Name,
		SKU:       p.SKU,
		Price:     p.Price,
		Stock:     p.Stock,
		IsActive:  p.IsActive,
		CreatedAt: p.CreatedAt,
		UpdatedAt: p.UpdatedAt,
	}
}
```

---

## 7. Adapter persistence (`infrastructure/persistence/`)

Ikuti `internal/modules/users/infrastructure/persistence/`:

```go
// product_model.go
package persistence

import (
	"time"

	"gia-starter-app-V1/internal/modules/product/domain"
	"gorm.io/gorm"
)

type ProductModel struct {
	ID        uint           `gorm:"primaryKey"`
	Name      string         `gorm:"size:150;not null"`
	SKU       string         `gorm:"size:64;not null;unique"`
	Price     float64        `gorm:"not null"`
	Stock     int            `gorm:"not null;default:0"`
	IsActive  bool           `gorm:"default:true"`
	CreatedAt time.Time      `gorm:"column:created_at"`
	UpdatedAt time.Time      `gorm:"column:updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at"`
}

func (ProductModel) TableName() string { return "products" }
func ToDomain(m *ProductModel) *domain.Product { /* ... */ }
func ToPersistence(p domain.Product) *ProductModel { /* ... */ }
```

`gorm_repository.go` — **wajib** memetakan error ke `ports.ErrNotFound`, memakai `WithContext(ctx)`, menangani `RowsAffected == 0`, dan mengisi `updated_at`:

```go
func (r *GormProductRepository) FindByID(ctx context.Context, id uint) (*domain.Product, error) {
	var model ProductModel
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&model).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ports.ErrNotFound
		}
		return nil, err
	}
	return ToDomain(&model), nil
}

func (r *GormProductRepository) Update(ctx context.Context, p domain.Product) error {
	updatedAt := p.UpdatedAt
	if updatedAt.IsZero() {
		updatedAt = time.Now()
	}
	result := r.db.WithContext(ctx).Model(&ProductModel{}).
		Where("id = ?", p.ID).
		Updates(map[string]any{
			"name": p.Name, "sku": p.SKU, "price": p.Price, "stock": p.Stock,
			"is_active": p.IsActive, "updated_at": updatedAt,
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ports.ErrNotFound
	}
	return nil
}
```

`Delete` memakai `r.db.WithContext(ctx).Where("id = ?", id).Delete(&ProductModel{})` (soft-delete otomatis karena `DeletedAt`) dan memetakan `RowsAffected == 0` ke `ports.ErrNotFound`.

---

## 8. Service (`services/product_service.go`)

Pola `internal/modules/users/services/user_service.go`: interface + struct + `ports` + `dto`, **tanpa `gorm`**:

- `Create`, `Get`, `List`, `Update`, `Delete` mengembalikan `*dto.ProductResponse` / `[]dto.ProductResponse` atau `error`.
- Cek `errors.Is(err, ports.ErrNotFound)` → `appErrors.ErrNotFound`; error lain → `appErrors.ErrInternal`.
- Validasi domain → `appErrors.NewAppError(http.StatusBadRequest, "VALIDATION_ERROR", "...")`.
- Konflik unik (`sku`) ditangkap lewat `*pgconn.PgError` kode `23505` (`constraint: products_sku_key`) → `409 SKU_EXISTS` (tambahkan kode ini ke tabel *Error Codes* di README).
- `Update`: set `updated.UpdatedAt = time.Now()` agar response `updated_at` konsisten dengan DB (ini pernah menjadi bug di `users`).
- `Delete`: cek existing dulu agar `404` terasa natural.

```go
func mapProductConflictError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		if pgErr.ConstraintName == "products_sku_key" {
			return appErrors.NewAppError(http.StatusConflict, "SKU_EXISTS", "SKU already registered")
		}
	}
	return appErrors.ErrInternal
}
```

---

## 9. Handler HTTP + anotasi Swagger (`http/products_handler.go`)

Setiap handler memakai `httpx.WriteError` dan `response.ApiSuccessResponse`, serta anotasi `swag` lengkap (`@Summary`, `@Description`, `@Tags`, `@Security`, `@Param`, `@Success`, `@Failure`, `@Router`):

```go
// CreateProduct godoc
// @Summary      Create a product
// @Description  Creates a new product (admin only)
// @Tags         Products
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request  body      dto.CreateProduct  true  "Create product payload"
// @Success      201      {object}  response.Response                            "Product created successfully"
// @Failure      400      {object}  response.Response{error=map[string]string}  "Validation error"
// @Failure      401      {object}  response.Response{error=map[string]string}
// @Failure      403      {object}  response.Response{error=map[string]string}
// @Failure      409      {object}  response.Response{error=map[string]string}
// @Failure      500      {object}  response.Response{error=map[string]string}
// @Router       /products [post]
func (h *ProductsHandler) CreateProduct(c *gin.Context) { /* bind -> service -> WriteError/ApiSuccessResponse */ }
```

> [!TIP]
> `@BasePath /api/v1` sudah didefinisikan di `cmd/api/main.go`, jadi `@Router /products [post]` otomatis menjadi `/api/v1/products`. Gunakan `parseProductID(c)` (`strconv.ParseUint(c.Param("id"), 10, 64)`, tolak `0` dengan `400 VALIDATION_ERROR`) seperti `internal/modules/users/http/users_handler.go`.

---

## 10. Wrapper kompatibilitas, mock, & wiring

1. `repositories/product_repository.go` (pola `users/repositories/user_repository.go`):
   ```go
   type ProductsRepository = ports.ProductRepository
   func NewProductsRepository(db *gorm.DB) ports.ProductRepository {
       return persistence.NewGormProductRepository(db)
   }
   ```
2. `repositories/mocks/product_repository_mock.go`: struct dengan `...Func` opsional per method (pola `users/repositories/mocks/user_repository_mock.go`).
3. `module.go` — DI manual + signature `Register` yang **menerima middleware auth**:
   ```go
   package product

   func NewModule(db *gorm.DB) *Module {
       repo := repositories.NewProductsRepository(db)
       svc := services.NewProductsService(repo)
       return &Module{handler: http.NewProductsHandler(svc)}
   }

   func (m *Module) Register(r *gin.RouterGroup, authenticate, adminOnly gin.HandlerFunc) {
       public := r.Group("/products")
       public.GET("", m.handler.List)
       public.GET("/:id", m.handler.Get)

       admin := r.Group("/products", authenticate, adminOnly)
       admin.POST("", m.handler.CreateProduct)
       admin.PUT("/:id", m.handler.UpdateProduct)
       admin.DELETE("/:id", m.handler.DeleteProduct)
   }
   ```
4. Daftarkan di **`internal/delivery/http/router.go`**:
   - tambah import `"gia-starter-app-V1/internal/modules/product"`
   - di dalam `v1 := r.Group("/api/v1") { ... }`, tambah:
     ```go
     productModule := product.NewModule(db)
     productModule.Register(v1, authenticate, adminOnly)
     ```
   - bila butuh rate limiting khusus, buat `middleware.RateLimit(ratelimit.NewMemoryLimiter(...))` di `SetupRouter` dan teruskan ke `Register`.

---

## 11. Tulis tes di tiap layer

Ikuti pola tes yang sudah ada:

| Layer | File | Pendekatan |
| :-- | :-- | :-- |
| Persistence | `infrastructure/persistence/gorm_repository_test.go` | `sqlmock` + GORM postgres: uji SQL, argumen (urutan alphabetical dari `Updates(map[string]any)`!), `ports.ErrNotFound`, soft-delete |
| Service | `services/product_service_test.go` | `mocks.ProductsRepositoryMock`: sukses, `ports.ErrNotFound` → `404`, `pgconn.PgError{Code:"23505"}` → `409 SKU_EXISTS`, validasi domain |
| Handler | `http/products_handler_test.go` | `gin.TestMode` + `httptest`: binding error `400`, ID invalid `400`, mapping `404`, response sukses tanpa field sensitif |
| Router (opsional) | `internal/delivery/http/router_test.go` | tambah kasus auth `401`/`403` untuk endpoint admin |

```bash
gofmt -w internal/modules/product internal/delivery/http
go vet ./...
go test -count=1 ./internal/modules/product/... -v
go test -count=1 ./...
```

---

## 12. Generate Swagger & perbarui README

1. Regenerate docs (setelah semua anotasi `@Router` final):
   ```bash
   ~/go/bin/swag init -g cmd/api/main.go --output docs
   ```
   Verifikasi path baru muncul:
   ```bash
   jq -r '.paths | keys[]' docs/swagger.json
   ```
   Cek pula `security: [{"BearerAuth": []}]` pada endpoint admin dan skema `dto.CreateProduct`, `dto.UpdateProduct`, `dto.ProductResponse`.

2. Uji langsung ke server (`JWT_SECRET=<>=32 byte` lalu `go run ./cmd/api`):
   - login sebagai admin → `Authorization: Bearer <token>`
   - `GET /api/v1/products` (publik), `POST` (admin), `GET /:id`, `PUT /:id`, `DELETE /:id`
   - pastikan `GET /swagger/index.html` & `/swagger/doc.json` menampilkan module baru
   - pastikan error `400`, `401`, `403`, `404`, `409` sesuai README

3. Perbarui **`README.md`**:
   - **Features**: sebut modul/fitur baru bila relevan
   - **Project Structure**: tambah pohon `internal/modules/product/`
   - **API Reference**: tambah sub-bagian `#### 📦 Products` berisi tabel endpoint, request body + tabel validasi, contoh response sukses, contoh error, dan aturan auth
   - **Error Codes**: tambah kode baru (mis. `SKU_EXISTS` 409)
   - **Testing**: tambah perintah `go test ./internal/modules/product/... -v` bila perlu

---

## Checklist Ringkas

- [ ] Migrasi `migrations/<timestamp>-products.sql` + `make migrate-up` + verifikasi tabel nyata
- [ ] `domain/` murni (tanpa Gin/GORM)
- [ ] `ports/repository.go` punya `ErrNotFound` + interface lengkap
- [ ] `dto/` punya request + `ProductResponse` (tanpa field sensitif) + `example:` untuk Swagger
- [ ] Adapter GORM: `WithContext`, `gorm.DeletedAt`, mapping `ports.ErrNotFound`, `updated_at` terisi
- [ ] Service: tanpa import `gorm`, `AppError` + `23505` conflict mapping
- [ ] Handler: `httpx.WriteError`, `response.ApiSuccessResponse`, anotasi Swagger lengkap
- [ ] `module.go` dengan `Register(r, authenticate, adminOnly)` + didaftarkan di `router.go`
- [ ] Mock + tes repository (sqlmock), service, handler
- [ ] `gofmt`, `go vet ./...`, `go test -count=1 ./...` ✅
- [ ] `~/go/bin/swag init -g cmd/api/main.go --output docs` ✅
- [ ] README: struktur, API Reference, Error Codes, Testing diperbarui
- [ ] Uji manual endpoint + Swagger UI terhadap DB nyata, lalu commit terpisah

## Jebakan Umum

1. **Jangan pakai scaffold `make make-module` apa adanya** — signature `Register`-nya belum cocok dan belum ada `ports/`/`infrastructure/`.
2. **Jangan mengimpor `gorm` di `services`** — gunakan `ports.ErrNotFound`.
3. **Urutan argumen `Updates(map[string]any)` di GORM adalah alphabetical** — sqlmock harus mengikuti urutan itu.
4. **Body `PUT` wajib JSON** (minimal `{}`); yang opsional adalah tiap field di dalamnya (memakai pointer `*T`).
5. **Jangan lupa `updated_at`** di response update agar tidak kembali `0001-01-01T00:00:00Z`.
6. **Swagger tidak menangkap komentar `//` di dalam body fungsi** — anotasi harus berupa doc comment tepat di atas deklarasi handler.
7. **Hindari admin menghapus/menonaktifkan akunnya sendiri** bila module menyentuh data admin (lihat guard di `users/services/user_service.go`).
