# 🌴 estara-backend

> **AI-Powered Integrated Palm Oil Plantation Management Information System**  
> *Sistem informasi terintegrasi perkebunan kelapa sawit yang dipersembahkan dengan semangat coding yang menyenangkan!*

---

## 🎯 Apa Itu estara-backend?

Bayangkan Anda punya perkebunan kelapa sawit yang luas, dengan ribuan blok tanaman, puluhan afdeling, beberapa estate, dan pabrik pengolahan yang sibuk 24/7. Data panen, angkutan, penerimaan TBS di pabrik, pemeliharaan, pupuk, SDM, keuangan — semuanya tersebar di spreadsheet, kertas, dan ingatan mandor.

**estara-backend** hadir untuk menyatukan semuanya dalam satu sistem yang:
- 🏗️ **Modular Monolith** — rapi, scalable, dan gampang di-maintain
- 🔐 **Secure by Default** — auth, authz, audit trail lengkap
- 🤖 **AI-Ready** — fondasi solid untuk AI Plantation Helper nanti
- 📊 **Data-Driven** — KPI, dashboard, dan laporan real-time

---

## 🏗️ Arsitektur Singkat

```
estara-backend/
├── cmd/
│   ├── api/       # Entry point HTTP server
│   ├── worker/    # Background jobs (nanti)
│   └── migrate/   # Database migration runner
├── internal/
│   ├── platform/          # 🛠️ Platform Layer (sudah jadi!)
│   │   ├── config.go      # 12-factor config dari env
│   │   ├── logger.go      # Structured JSON logging (slog)
│   │   ├── db.go          # PostgreSQL/MySQL connection pool
│   │   ├── httpserver.go  # Chi router + middleware
│   │   ├── auth.go        # Argon2id + JWT + Rate Limiter + CSRF
│   │   ├── authz.go       # RBAC + Scope-based (company/estate/afdeling/blok)
│   │   └── audit.go       # Audit trail CREATE/UPDATE/DELETE/LOGIN/LOGOUT
│   └── modules/
│       ├── masterdata/    # Company, Estate, Afdeling, Block
│       └── platform/      # Platform-level modules
├── db/
│   ├── migrations/        # SQL migrations (4 file sudah jalan)
│   ├── queries/           # SQL queries (sqlc nanti)
│   └── seeds/             # Seed data
├── api/                   # OpenAPI/Swagger spec
├── go.mod & go.sum
└── PRD.md & PROGRESS.md   # Dokumentasi proyek
```

---

## ✨ Fitur yang Sudah Siap (R0 Foundation)

| Layer | Status | Detail |
|-------|--------|--------|
| **Config** | ✅ | Load dari env, default sensible, validasi tipe |
| **Logger** | ✅ | JSON structured, level configurable, request ID |
| **Database** | ✅ | Connection pool pgx, context-aware, health check |
| **HTTP Server** | ✅ | Chi v5, middleware: request-id, logging, recovery, timeout |
| **Auth** | ✅ | Argon2id hash, JWT token, login/logout, rate limiter, CSRF |
| **Authz** | ✅ | RBAC (SuperAdmin, Admin, Manager, Operator, Viewer), Permission-based, Data Scope (hierarki company→estate→afdeling→blok) |
| **Audit** | ✅ | Trail lengkap + HTTP middleware auto-capture |
| **Database Schema** | ✅ | 4 tabel: companies, estates, afdelings, blocks dengan FK, index, soft-delete |

**Test Coverage:** 32 test passing di platform layer 🎉

---

## 🛠️ Tech Stack

| Kategori | Teknologi | Versi |
|----------|-----------|-------|
| **Language** | Go | 1.26.8 |
| **Router** | Chi | v5.5.0 |
| **Database** | PostgreSQL / MySQL 8.4 | pgx v5.13.0 |
| **Auth** | Argon2id (golang.org/x/crypto) | v0.61.0 |
| **Validation** | go-playground/validator | v10.30.6 |
| **Migration** | golang-migrate/migrate | v4.20.1 |
| **Logging** | log/slog (stdlib) | Built-in |
| **Testing** | testing (stdlib) + testify | Built-in |

---

## 🚀 Quick Start

### Prasyarat
- Go 1.26+
- MySQL 8.4+ atau PostgreSQL 15+
- Make (opsional, tapi recommended)

### Instalasi

```bash
# Clone repo
git clone https://github.com/budieqnet/estara-backend.git
cd estara-backend

# Download dependencies
go mod download

# Copy config template
cp .env.example .env  # Edit sesuai environment Anda

# Jalankan migration
go run cmd/migrate/main.go

# Start server
go run cmd/api/main.go
```

Server akan jalan di `http://localhost:8080` (default).

### Environment Variables

| Variable | Default | Deskripsi |
|----------|---------|-----------|
| `APP_ENV` | `development` | Environment: development/staging/production |
| `HTTP_ADDR` | `:8080` | Alamat bind HTTP server |
| `DB_DRIVER` | `mysql` | Driver database: mysql/postgres |
| `DB_DSN` | - | Data Source Name (wajib diisi) |
| `JWT_SECRET` | - | Secret untuk signing JWT (min 32 char) |
| `LOG_LEVEL` | `info` | Level log: debug/info/warn/error |
| `RATE_LIMIT_RPS` | `100` | Request per second per IP |
| `CORS_ALLOWED_ORIGINS` | `*` | Origin yang diizinkan CORS |

---

## 🗄️ Database Schema (Ringkas)

```sql
companies
  ├── id (PK)
  ├── name, code (unique)
  ├── address, phone, email
  ├── npwp, license_number
  ├── is_active, created_at, updated_at, deleted_at

estates
  ├── id (PK)
  ├── company_id (FK → companies)
  ├── name, code (unique per company)
  ├── location, area_hectare
  ├── is_active, created_at, updated_at, deleted_at

afdelings
  ├── id (PK)
  ├── estate_id (FK → estates)
  ├── name, code (unique per estate)
  ├── area_hectare, planting_year
  ├── is_active, created_at, updated_at, deleted_at

blocks
  ├── id (PK)
  ├── afdeling_id (FK → afdelings)
  ├── name, code (unique per afdeling)
  ├── variety, planting_year, area_hectare
  ├── palm_count, spacing
  ├── is_active, created_at, updated_at, deleted_at
```

Semua tabel punya `deleted_at` untuk soft-delete dan index yang tepat untuk query hierarki.

---

## 🔐 Auth & Authz Cheat Sheet

### Roles & Permissions

| Role | Scope | Permissions |
|------|-------|-------------|
| **SuperAdmin** | Global | Semua permission, bypass scope |
| **Admin** | Company | Kelola company, estate, user, role |
| **Manager** | Estate | Kelola afdeling, blok, laporan estate |
| **Operator** | Afdeling | Input panen, pemeliharaan, aktivitas harian |
| **Viewer** | Blok | Read-only data blok & laporan |

### Scope Hierarchy
```
Company (level 1)
  └── Estate (level 2)
        └── Afdeling (level 3)
              └── Block (level 4)
```

User hanya bisa akses data di scope mereka dan di bawahnya. SuperAdmin bebas.

### API Endpoints (Planned)

```
POST   /api/v1/auth/login           # Login
POST   /api/v1/auth/logout          # Logout
POST   /api/v1/auth/refresh         # Refresh token

GET    /api/v1/companies            # List company (scope-aware)
POST   /api/v1/companies            # Create company (SuperAdmin)
GET    /api/v1/companies/:id        # Get company
PUT    /api/v1/companies/:id        # Update company
DELETE /api/v1/companies/:id        # Soft delete company

GET    /api/v1/estates              # List estate (scope-aware)
POST   /api/v1/estates              # Create estate
... (crud serupa untuk afdeling & block)
```

---

## 🧪 Testing

```bash
# Unit test platform layer
go test -v ./internal/platform/...

# Semua test
go test ./...

# Dengan coverage
go test -cover ./internal/platform/...

# Race detector
go test -race ./internal/platform/...
```

**Current Status:** 32 PASS, 0 FAIL ✅

---

## 📁 Struktur Modul (Domain-Driven)

```
internal/modules/masterdata/
├── domain/
│   ├── company.go      # Entity, Request, Response
│   ├── estate.go       # (coming soon)
│   ├── afdeling.go     # (coming soon)
│   └── block.go        # (coming soon)
├── repository/         # Data access (sqlc)
├── service/            # Business logic
├── transport/          # HTTP handlers
└── module.go           # Wire dependencies
```

Prinsip: **Interface di sisi konsumen**, **Standard library first**, **Error handling eksplisit**.

---

## 🤖 AI Integration (Roadmap)

estara-backend dirancang **AI-Ready** sejak hari pertama:

| Fase | Fitur AI | Status |
|------|----------|--------|
| R1 | Data Quality Monitor | 📋 Planned |
| R2 | Anomaly Detection (panen, biaya, produksi) | 📋 Planned |
| R3 | AI Plantation Assistant (chat) | 📋 Planned |
| R4 | RAG Knowledge Base (SOP, best practice) | 📋 Planned |
| R5 | Decision Support & Recommendation Engine | 📋 Planned |

**Prinsip AI:** Manusia tetap memegang keputusan. AI hanya *decision support* dengan *grounded*, *traceable*, *explainable* recommendations.

---

## 📚 Dokumentasi

| File | Deskripsi |
|------|-----------|
| `PRD.md` | Product Requirements Document (690 baris, detail banget) |
| `PROGRESS.md` | Progress tracking per langkah & milestone |
| `prompt-go-js.md` | Master prompt & panduan development (3108 baris!) |
| `api/openapi.yaml` | OpenAPI 3.1 spec (coming soon) |

---

## 🗺️ Roadmap Rilis

| Rilis | Nama | Fokus | Target |
|-------|------|-------|--------|
| **R0** | Foundation | Platform layer, auth, authz, audit, masterdata CRUD | ✅ Done |
| **R1** | MVP Harvest | Panen, angkutan, penerimaan pabrik, KPI dasar | 🔄 In Progress |
| **R2** | Operations | Pemeliharaan, pupuk, SDM, inventory | 📋 Planned |
| **R3** | Mill & Finance | Pabrik, keuangan, penjualan, procurement | 📋 Planned |
| **R4** | AI Core | Anomaly detection, data quality, assistant | 📋 Planned |
| **R5** | AI Advanced | RAG, decision support, predictive | 📋 Planned |

---

## 🤝 Contributing

Kami terbuka untuk kontribusi! Tapi karena ini proyek internal perusahaan, silakan hubungi tim terlebih dahulu.

**Coding Style:**
- `gofmt` / `gofumpt` wajib
- `go vet` harus clean
- Test coverage minimal 80% untuk business logic
- Commit message: Conventional Commits (`feat:`, `fix:`, `refactor:`, dll)

---

## 📄 License

Proyek ini proprietary milik **PT. Estara** (atau nama perusahaan Anda).  
Tidak untuk distribusi publik tanpa izin tertulis.

---

## 🙏 Acknowledgments

- **Go Team** — untuk bahasa yang bikin coding jadi enjoy
- **Chi Router** — HTTP router yang ringan & cepat
- **pgx** — PostgreSQL driver terbaik di ekosistem Go
- **golang.org/x/crypto** — Argon2id implementation yang solid
- **Andrej Karpathy** — guidelines coding yang bikin kita pikir dua kali sebelum over-engineering

---

## 📞 Contact

| Role | Nama | Email |
|------|------|-------|
| Product Owner | [Nama PO] | po@estara.com |
| Tech Lead | [Nama TL] | techlead@estara.com |
| Backend Team | Tim Backend | backend@estara.com |

---

> **Happy Coding!** 🎉  
> *Dibangun dengan ❤️, ☕, dan semangat *gotong royong* tim estara.*

---

**Repository:** https://github.com/budieqnet/estara-backend  
**Issues:** https://github.com/budieqnet/estara-backend/issues  
**Wiki:** https://github.com/budieqnet/estara-backend/wiki