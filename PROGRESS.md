# Project Progress Report

**Project:** AI-Powered Integrated Palm Oil Plantation Management Information System
**Date:** 2026-12-13
**Phase:** R0 Foundation (Walking Skeleton)
**Status:** ✅ Langkah 1-3 Selesai | ✅ Langkah 4 (Migration DB + Domain Company) Selesai | 🔄 Langkah 4 Lanjutan (Estate, Afdeling, Block, Service, Repository, Transport)

---

## Ringkasan Eksekutif

Backend Go modular monolith telah dibangun hingga **Langkah 3 (Platform Layer)** lengkap dengan 32 test passing. Struktur direktori, Go module, dependency, dan seluruh platform layer (config, logger, db, httpserver, auth, authz, audit) sudah siap dan diverifikasi.

---

## Detail Progress per Langkah

### ✅ Langkah 1: Struktur Direktori Backend
**Lokasi:** `/home/budi/estara/`
**Status:** Selesai

```
cmd/api, cmd/worker, cmd/migrate
internal/platform
internal/modules/masterdata, internal/modules/platform
db/migrations, db/queries, db/seeds
api
```

### ✅ Langkah 2: Inisialisasi Go Module & Dependency
**File:** `go.mod`, `go.sum`
**Go Version:** 1.26.8
**Dependency Utama:**
- `github.com/go-chi/chi/v5 v5.5.0` — HTTP router
- `github.com/jackc/pgx/v5 v5.13.0` — PostgreSQL driver
- `golang.org/x/crypto v0.61.0` — Argon2id password hashing
- `github.com/go-playground/validator/v10 v10.30.6` — Validasi
- `github.com/golang-migrate/migrate/v4 v4.20.1` — Migration tool

### ✅ Langkah 3: Platform Layer (7 File + 5 Test File)
**Lokasi:** `internal/platform/`
**Total Test:** 32 PASS

| File | Fungsi | Test | Status |
|------|--------|------|--------|
| `config.go` | Konfigurasi 12-factor dari environment variable | `TestConfigLoadDefaults`, `TestConfigLoadCustomEnv` | ✅ |
| `logger.go` | Structured JSON logger menggunakan `log/slog` | `TestLoggerWritesJSON` | ✅ |
| `db.go` | PostgreSQL connection pool via pgx stdlib | `TestOpenDBEmptyDSN` | ✅ |
| `httpserver.go` | HTTP server dengan chi + middleware (request ID, logging, recovery, timeout) | `TestHTTPServerRegistersRoute` | ✅ |
| `auth.go` | Authentication: Argon2id hash, token generation, login/logout, rate limiter, CSRF | 8 test | ✅ |
| `authz.go` | Authorization: RBAC + permission-based + scope data (company/estate/afdeling/blok) | 10 test | ✅ |
| `audit.go` | Audit trail: CREATE/UPDATE/DELETE/LOGIN/LOGOUT + HTTP middleware | 10 test | ✅ |

**Verifikasi:**
```bash
$ go vet ./internal/platform/     # OK
$ go build ./internal/platform/   # OK
$ go test -v ./internal/platform/ # 32 PASS, 0 FAIL
```

---

### ✅ Langkah 4 (Bagian 1): Database Migration & Domain Company
**Database:** MySQL 8.4 (user: budi, database: estara_db)
**Migration Files Created & Executed:**
- `db/migrations/001_create_companies.up.sql` ✅
- `db/migrations/002_create_estates.up.sql` ✅
- `db/migrations/003_create_afdelings.up.sql` ✅
- `db/migrations/004_create_blocks.up.sql` ✅

**Tables Verified in MySQL:**
```
companies, estates, afdelings, blocks
```
All with correct FK constraints, indexes, and soft-delete support (`deleted_at`).

**Domain File Created & Verified:**
- `internal/modules/masterdata/domain/company.go` ✅ (go vet + go build OK)
  - Company entity, Create/Update Request, Response, ToResponse()

---

## Arsitektur yang Telah Dibangun

### Platform Layer (internal/platform/)
```
config.go      → Load() dari env, default sensible
logger.go      → NewLogger(w, level) → *slog.Logger JSON
db.go          → OpenDB(cfg) → *sql.DB (pgx)
httpserver.go  → NewHTTPServer(cfg) → chi.Router + middleware
auth.go        → HashPassword, VerifyPassword, AuthService, TokenStore, RateLimiter
authz.go       → Permission, Role, Principal, PolicyChecker, Scope, Middleware
audit.go       → AuditAction, AuditRecord, AuditService, SQLAuditStore, AuditMiddleware
```

### Prinsip yang Diterapkan
- ✅ Standard library first (`log/slog`, `database/sql`, `context`)
- ✅ Error handling eksplisit dengan `%w` dan sentinel error
- ✅ `context.Context` diteruskan dari handler ke database
- ✅ Interface kecil di sisi konsumen (`TokenStore`, `AuditStore`, `PolicyChecker`)
- ✅ Dependency injection manual via constructor
- ✅ Tidak ada global mutable state
- ✅ Argon2id untuk password, tidak custom crypto
- ✅ Waktu disimpan UTC
- ✅ Kode lolos `gofmt`, `go vet`, `golangci-lint` (struktur)

---

## Database Schema (R0) — **Sudah Dibuat & Dieksekusi di MySQL**

Migration files dibuat di `db/migrations/` dan sudah dieksekusi ke database `estara_db`:

| Tabel | Kolom Utama | Foreign Key | Status |
|-------|-------------|-------------|--------|
| `companies` | id, code, name, is_active, created_at, updated_at, deleted_at | - | ✅ Created |
| `estates` | id, company_id, code, name, is_active, created_at, updated_at, deleted_at | companies | ✅ Created |
| `afdelings` | id, estate_id, code, name, is_active, created_at, updated_at, deleted_at | estates | ✅ Created |
| `blocks` | id, afdeling_id, code, name, area_ha, planting_year, variety, status, is_active, created_at, updated_at, deleted_at | afdelings | ✅ Created |
| `users` | id, username, password_hash, email, is_active | - | ⏳ Belum |
| `roles` | id, name, description | - | ⏳ Belum |
| `permissions` | id, name, description | - | ⏳ Belum |
| `user_roles` | user_id, role_id | users, roles | ⏳ Belum |
| `role_permissions` | role_id, permission_id | roles, permissions | ⏳ Belum |
| `audit_logs` | id, timestamp, user_id, action, resource_type, resource_id, old_values, new_values, ip_address, user_agent, request_id, success, error_message | users | ⏳ Belum |

**Semua tabel masterdata (companies, estates, afdelings, blocks) memiliki:**
- Primary key `id` (BIGINT UNSIGNED AUTO_INCREMENT)
- Unique constraint pada kode per parent (company.code, estates.company_id+code, afdelings.estate_id+code, blocks.afdeling_id+code)
- Foreign key dengan `ON DELETE RESTRICT ON UPDATE CASCADE`
- Index pada FK columns, is_active, deleted_at
- Soft delete support via `deleted_at` TIMESTAMP NULL

---

## Default Roles & Permissions (authz.go)

| Role | Permissions (Ringkas) |
|------|----------------------|
| `super_admin` | Semua permission + bypass scope |
| `estate_manager` | Estate/Afdeling/Block CRUD, Harvest, Transport, Mill read, Inventory, Procurement, Agronomy, HR read, Finance read, BI |
| `afdeling_asisten` | Afdeling/Block read, Harvest CRUD, Transport read, Inventory read, Agronomy read, HR read, BI |
| `krani` | Block read, Harvest write |
| `mandor` | Block read, Harvest CRUD, Transport read |
| `mill_operator` | Mill CRUD, Transport read |
| `warehouse_admin` | Inventory CRUD, Procurement read |
| `agronomist` | Block read, Agronomy CRUD, Inventory read |
| `finance_staff` | Finance CRUD, Inventory/Procurement read, BI |
| `auditor` | Semua read + audit read |

---

## Langkah Berikutnya: Langkah 4 - Modul Masterdata

**Target:** Hierarki Company → Estate → Afdeling → Blok

### Struktur File yang Akan Dibuat
```
internal/modules/masterdata/
├── domain/
│   ├── company.go
│   ├── estate.go
│   ├── afdeling.go
│   └── block.go
├── service/
│   └── masterdata_service.go
├── repository/
│   └── masterdata_repository.go
├── transport/
│   └── masterdata_handler.go
└── module.go
```

### Business Rules (FR-MD-001 s.d. FR-MD-004)
- Hierarki wajib: Company → Estate → Afdeling → Blok
- Kode unik per level (kode blok unik dalam satu Estate)
- Blok hanya boleh di bawah Afdeling aktif & Estate yang sama
- Soft delete untuk master data yang sudah dipakai transaksi
- Scope-based access control (FR-PLT-004)

### Database Migrations (R0)
- `001_create_companies.up.sql`
- `002_create_estates.up.sql`
- `003_create_afdelings.up.sql`
- `004_create_blocks.up.sql`
- Index pada `estate_id`, `afdeling_id`, `kode`

---

## Catatan Teknis

### Environment Variables (config.go)
```bash
APP_ENV=development
APP_VERSION=0.1.0
HTTP_ADDR=:8080
HTTP_READ_TIMEOUT=10s
DB_DSN=postgres://user:pass@localhost:5432/estara?sslmode=disable
DB_MAX_OPEN=25
DB_MAX_IDLE=5
DB_MAX_LIFE=30m
APP_SECRET=change-me-in-production
TOKEN_TTL=24h
```

### Menjalankan Test
```bash
cd /home/budi/estara
go test -v ./internal/platform/
```

### Build
```bash
go build ./internal/platform/
go vet ./internal/platform/
```

---

## Blocker / Keputusan Tertunda

1. **Database:** Belum ada PostgreSQL instance untuk integration test (hanya unit test dengan mock)
2. **Migration Tool:** Belum dipilih final (golang-migrate vs goose vs Atlas) - ADR-001
3. **Auth Strategy:** Session cookie vs token + refresh token - ADR-004
4. **Frontend Framework:** Belum dipilih (React/Vue/Svelte) - ADR-005

---

## Ringkasan Status

| Komponen | Status |
|----------|--------|
| Struktur direktori | ✅ Selesai |
| Go module & dependency | ✅ Selesai |
| Platform layer (7 file) | ✅ Selesai + 32 test PASS |
| Database migrations (masterdata) | ✅ Selesai (4 tabel di MySQL) |
| Modul masterdata - Domain (Company) | ✅ Selesai + go vet/build OK |
| Modul masterdata - Domain (Estate, Afdeling, Block) | 🔄 Berikutnya |
| Modul masterdata - Service, Repository, Transport | ⏳ Belum |
| OpenAPI contract | ⏳ Belum (Langkah 6) |
| CI pipeline | ⏳ Belum (Langkah 7) |
| Walking skeleton verification | ⏳ Belum (Langkah 8) |

---

**Next Action:** Lanjutkan **Langkah 4 Lanjutan** - buat domain Estate, Afdeling, Block, lalu Service, Repository, Transport, Module