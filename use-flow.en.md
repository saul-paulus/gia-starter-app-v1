# Guide to Adding a New Module (Example: `product`)

[🇮🇩 Versi Bahasa Indonesia](use-flow.md)

This document is the **standard workflow** for adding a new module to *GIA Starter App* so that it stays consistent with the **Modular Clean Architecture (Ports & Adapters)** already used by `users` and `auth`, all the way to complete API documentation in Swagger and README.

> [!IMPORTANT]
> `make make-module name=product` **only generates the legacy scaffold** (`Register(r *gin.RouterGroup)`, with no `ports/`, `infrastructure/`, or mappers). Use this guide as the reference so the new module matches project standards instead of taking that scaffold as-is. See also the note in `README.md` under *CLI Module Generator*.

---

## 0. Rules to follow

| Rule | Detail |
| :-- | :-- |
| **Dependency inward** | `domain` = plain Go (no Gin/GORM/JWT/bcrypt). `services` only depend on `domain`, `dto`, and `ports` — **must never import `gorm.io/gorm` or `github.com/gin-gonic/gin`**. |
| **Error boundary** | The GORM adapter translates `gorm.ErrRecordNotFound` / `RowsAffected == 0` into `ports.ErrNotFound`. Services return `*appErrors.AppError`; handlers call `httpx.WriteError(c, err)`. |
| **Consistent response** | Success: `response.ApiSuccessResponse(status, message, data)`. Error: `response.ApiErrorResponse` (format `{"success":false,"response_code":...,"message":"...","error":{"code":"..."}}`). |
| **Context** | Every repository/service method accepts `ctx context.Context` and forwards it to `db.WithContext(ctx)`. |
| **Security** | Write/management endpoints are protected by `authenticate` + `adminOnly`; public read endpoints need no auth. Admin status/role is re-checked against the DB on every request. |
| **Manual DI** | No DI framework; all wiring is assembled in `module.go` and registered in `internal/delivery/http/router.go`. |
| **Soft delete** | The `deleted_at` column is mapped as `gorm.DeletedAt` in the GORM model. |

---

## 1. Design the API contract & database schema

Example `product` module:

| Method | Endpoint | Access | Description |
| :-- | :-- | :-- | :-- |
| `GET` | `/api/v1/products` | Public | List non-deleted products |
| `GET` | `/api/v1/products/:id` | Public | Product detail |
| `POST` | `/api/v1/products` | Admin | Create a product |
| `PUT` | `/api/v1/products/:id` | Admin | Partial update |
| `DELETE` | `/api/v1/products/:id` | Admin | Soft-delete (`deleted_at`) |

The `products` table follows the real column conventions used by `users`:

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

## 2. Create a migration & apply it to the database

Create `migrations/20261223100000-products.sql` (format `YYYYMMDDHHMMSS-name.sql`, or `make migrate-new name=products`) following the `-- +migrate Up/Down` and `StatementBegin/End` convention:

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

Run (the Makefile loads `.env` automatically):

```bash
make migrate-status
make migrate-up
```

> [!NOTE]
> `dbconfig.yml` reads `${DB_USER}`, `${DB_PASSWORD}`, etc. from the shell environment; `make migrate-*` loads `.env` before invoking `sql-migrate`. Verify the table with `psql` before continuing.

---

## 3. Module directory structure

Create the following under `internal/modules/product/`:

```text
internal/modules/product/
├── domain/
│   └── product.go               # Pure entity + invariant validation
├── dto/
│   ├── create_product.go        # POST request + binding/swag example
│   ├── update_product.go        # PUT request (pointer fields)
│   └── product_response.go      # Public response + FromDomain
├── ports/
│   └── repository.go            # ErrNotFound + ProductRepository
├── infrastructure/
│   └── persistence/
│       ├── product_model.go     # GORM model + ToDomain/ToPersistence mappers
│       └── gorm_repository.go   # Implementation of ports.ProductRepository
├── services/
│   └── product_service.go       # Use cases + business rules
├── http/
│   └── products_handler.go      # Gin handlers + Swagger annotations
├── repositories/
│   ├── product_repository.go    # Compatibility wrapper (port alias)
│   └── mocks/
│       └── product_repository_mock.go
├── module.go                    # DI wiring + Register(...)
└── (tests in each layer, see Step 11)
```

---

## 4. Pure domain (`domain/product.go`)

No framework/DB imports. Follow `internal/modules/users/domain/user.go`:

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

Include the **`ErrNotFound` sentinel** so services never need to import `gorm`:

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

## 6. DTO + response mapper (`dto/`)

Use `binding` for Gin validation and `example:` for Swagger (pattern from `internal/modules/users/dto/`):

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

## 7. Persistence adapter (`infrastructure/persistence/`)

Follow `internal/modules/users/infrastructure/persistence/`:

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

`gorm_repository.go` — **must** map errors to `ports.ErrNotFound`, use `WithContext(ctx)`, handle `RowsAffected == 0`, and populate `updated_at`:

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

`Delete` uses `r.db.WithContext(ctx).Where("id = ?", id).Delete(&ProductModel{})` (soft-delete happens automatically thanks to `DeletedAt`) and maps `RowsAffected == 0` to `ports.ErrNotFound`.

---

## 8. Service (`services/product_service.go`)

Follow `internal/modules/users/services/user_service.go`: interface + struct + `ports` + `dto`, **without `gorm`**:

- `Create`, `Get`, `List`, `Update`, `Delete` return `*dto.ProductResponse` / `[]dto.ProductResponse` or `error`.
- Check `errors.Is(err, ports.ErrNotFound)` → `appErrors.ErrNotFound`; other errors → `appErrors.ErrInternal`.
- Domain validation → `appErrors.NewAppError(http.StatusBadRequest, "VALIDATION_ERROR", "...")`.
- Unique constraint conflicts (`sku`) are caught via `*pgconn.PgError` code `23505` (`constraint: products_sku_key`) → `409 SKU_EXISTS` (add this code to the *Error Codes* table in README).
- `Update`: set `updated.UpdatedAt = time.Now()` so the response's `updated_at` matches the DB (this was once a bug in `users`).
- `Delete`: check existence first so `404` feels natural.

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

## 9. HTTP handler + Swagger annotations (`http/products_handler.go`)

Every handler uses `httpx.WriteError` and `response.ApiSuccessResponse`, plus complete `swag` annotations (`@Summary`, `@Description`, `@Tags`, `@Security`, `@Param`, `@Success`, `@Failure`, `@Router`):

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
> `@BasePath /api/v1` is already declared in `cmd/api/main.go`, so `@Router /products [post]` automatically becomes `/api/v1/products`. Use `parseProductID(c)` (`strconv.ParseUint(c.Param("id"), 10, 64)`, rejecting `0` with `400 VALIDATION_ERROR`) as in `internal/modules/users/http/users_handler.go`.

---

## 10. Compatibility wrapper, mock, & wiring

1. `repositories/product_repository.go` (pattern from `users/repositories/user_repository.go`):
   ```go
   type ProductsRepository = ports.ProductRepository
   func NewProductsRepository(db *gorm.DB) ports.ProductRepository {
       return persistence.NewGormProductRepository(db)
   }
   ```
2. `repositories/mocks/product_repository_mock.go`: struct with an optional `...Func` field per method (pattern from `users/repositories/mocks/user_repository_mock.go`).
3. `module.go` — manual DI + a `Register` signature that **accepts auth middleware**:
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
4. Register in **`internal/delivery/http/router.go`**:
   - add the import `"gia-starter-app-V1/internal/modules/product"`
   - inside `v1 := r.Group("/api/v1") { ... }`, add:
     ```go
     productModule := product.NewModule(db)
     productModule.Register(v1, authenticate, adminOnly)
     ```
   - if custom rate limiting is needed, create `middleware.RateLimit(ratelimit.NewMemoryLimiter(...))` in `SetupRouter` and pass it to `Register`.

---

## 11. Write tests in every layer

Follow the existing test patterns:

| Layer | File | Approach |
| :-- | :-- | :-- |
| Persistence | `infrastructure/persistence/gorm_repository_test.go` | `sqlmock` + GORM postgres: verify SQL, arguments (alphabetical order from `Updates(map[string]any)`!), `ports.ErrNotFound`, soft-delete |
| Service | `services/product_service_test.go` | `mocks.ProductsRepositoryMock`: success, `ports.ErrNotFound` → `404`, `pgconn.PgError{Code:"23505"}` → `409 SKU_EXISTS`, domain validation |
| Handler | `http/products_handler_test.go` | `gin.TestMode` + `httptest`: binding error `400`, invalid ID `400`, `404` mapping, success response without sensitive fields |
| Router (optional) | `internal/delivery/http/router_test.go` | add `401`/`403` auth cases for admin endpoints |

```bash
gofmt -w internal/modules/product internal/delivery/http
go vet ./...
go test -count=1 ./internal/modules/product/... -v
go test -count=1 ./...
```

---

## 12. Generate Swagger & update README

1. Regenerate docs (once all `@Router` annotations are final):
   ```bash
   ~/go/bin/swag init -g cmd/api/main.go --output docs
   ```
   Verify the new paths appear:
   ```bash
   jq -r '.paths | keys[]' docs/swagger.json
   ```
   Also check `security: [{"BearerAuth": []}]` on admin endpoints and the `dto.CreateProduct`, `dto.UpdateProduct`, `dto.ProductResponse` schemas.

2. Test directly against the server (`JWT_SECRET=<>=32 bytes`, then `go run ./cmd/api`):
   - log in as admin → `Authorization: Bearer <token>`
   - `GET /api/v1/products` (public), `POST` (admin), `GET /:id`, `PUT /:id`, `DELETE /:id`
   - confirm `GET /swagger/index.html` & `/swagger/doc.json` show the new module
   - confirm `400`, `401`, `403`, `404`, `409` errors match the README

3. Update **`README.md`**:
   - **Features**: mention the new module/feature when relevant
   - **Project Structure**: add the `internal/modules/product/` tree
   - **API Reference**: add a `#### 📦 Products` subsection with the endpoint table, request body + validation table, success response example, error example, and auth rules
   - **Error Codes**: add new codes (e.g. `SKU_EXISTS` 409)
   - **Testing**: add `go test ./internal/modules/product/... -v` if needed

---

## Quick Checklist

- [ ] Migration `migrations/<timestamp>-products.sql` + `make migrate-up` + verify the real table
- [ ] `domain/` is pure (no Gin/GORM)
- [ ] `ports/repository.go` has `ErrNotFound` + full interface
- [ ] `dto/` has requests + `ProductResponse` (no sensitive fields) + `example:` for Swagger
- [ ] GORM adapter: `WithContext`, `gorm.DeletedAt`, `ports.ErrNotFound` mapping, populated `updated_at`
- [ ] Service: no `gorm` import, `AppError` + `23505` conflict mapping
- [ ] Handler: `httpx.WriteError`, `response.ApiSuccessResponse`, complete Swagger annotations
- [ ] `module.go` with `Register(r, authenticate, adminOnly)` + registered in `router.go`
- [ ] Mock + tests for repository (sqlmock), service, handler
- [ ] `gofmt`, `go vet ./...`, `go test -count=1 ./...` ✅
- [ ] `~/go/bin/swag init -g cmd/api/main.go --output docs` ✅
- [ ] README: structure, API Reference, Error Codes, Testing updated
- [ ] Manual endpoint + Swagger UI verification against the real DB, then commit separately

## Common Pitfalls

1. **Do not use the `make make-module` scaffold as-is** — its `Register` signature does not match and it lacks `ports/`/`infrastructure/`.
2. **Never import `gorm` in `services`** — use `ports.ErrNotFound`.
3. **GORM's `Updates(map[string]any)` argument order is alphabetical** — sqlmock expectations must follow that order.
4. **The `PUT` body is required JSON** (at least `{}`); only the individual fields inside it are optional (pointer `*T`).
5. **Do not forget `updated_at`** in the update response, otherwise it returns `0001-01-01T00:00:00Z`.
6. **Swagger ignores `//` comments inside a function body** — annotations must be a doc comment directly above the handler declaration.
7. **Prevent an admin from deleting/deactivating their own account** if the module touches admin data (see the guard in `users/services/user_service.go`).
