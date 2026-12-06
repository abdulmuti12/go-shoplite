# API BACKEND LAP | Go + GORM migration baseline

**Status: migration baseline / not production-ready.** This is a functional Go implementation scaffold based on the attached Laravel 11 project (`API_BACKEND_LAP-role-management-update.zip`). It is **not** a verified 1:1 Laravel replacement. The original frontend-facing paths, selected response DTOs, and principal role/administration use cases have been ported as a starting point; feature-by-feature integration tests are required before cutover.

Panduan frontend customer berisi daftar endpoint, metode HTTP, serta contoh request dan response. [Buka panduan integrasi API customer](docs/CUSTOMER_API.md).

## Struktur: Hexagonal / Ports & Adapters

```text
cmd/
  api/                    HTTP entry point
  migrate/                explicit forward-only MySQL schema migration
  seed/                   idempotent Super Admin / Editor / menus / admin seed
internal/
  domain/entity/          identity models and field registry
  domain/ports/           domain interfaces, no GORM imports
  application/crud/       request-level CRUD rules and allowlisting
  application/identity/   login, credentials, password reset and tokens
  application/catalog/    product-mades relationship use case
  application/roles/      menu and role use cases
  adapters/repository/gormrepo/  GORM-backed ports
  adapters/transport/httpapi/    HTTP routing, DTO mapping, auth checks
  platform/config/        environment configuration
  platform/database/      MySQL and versioned migrator
  platform/security/      JWT HS256
  platform/storage/       upload validation
  platform/mail/          SMTP adapter
migrations/               forward-only SQL and destructive reference down SQL
reference/laravel/        original route and admin-seeder references
```

## Menjalankan di database BARU

1. Buat database MySQL 8 kosong bernama `lap_go` dan user yang hanya memiliki izin sesuai kebutuhan.
2. Copy `.env.example` menjadi `.env` dan isi nilai sebenarnya. Perintah `go run` **tidak membaca `.env` otomatis**; export variabel tersebut di shell, atau gunakan tool seperti `direnv`.
3. Install Go 1.23+ dan unduh dependencies dengan `go mod tidy` (internet diperlukan; repository ini tidak berisi vendor/Golang dependency cache).
4. Jalankan `go run ./cmd/migrate` **hanya di database development yang baru**.
5. Atur `SEED_ADMIN_EMAIL`, `SEED_ADMIN_NAME`, dan `SEED_ADMIN_PASSWORD` (minimal 12 karakter); jalankan `go run ./cmd/seed`.
6. Jalankan `go run ./cmd/api`.
7. Test dengan `curl http://localhost:8080/api/check-route` lalu login:

```bash
curl -X POST http://localhost:8080/api/admins/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"admin@example.com","password":"PASSWORD_SEED_YANG_ANDA_BUAT"}'
```

**Pada server production existing:** backup database dan folder `storage` terlebih dahulu. **Jangan** jalankan skema latest-state ini langsung ke database Laravel yang sudah terisi. SQL snapshot `0001_initial_schema.up.sql` dibuat untuk database baru, bukan otomatis mengonversi 60+ Laravel migration historis atau mentransfer data lokasi. Migrator mencatat checksum via `go_schema_migrations`, tetapi MySQL DDL tidak atomic. Down SQL sangat destruktif; tidak pernah dijalankan otomatis.

## Compatibilitas yang ditargetkan

- Prefix `/api/admins/`, `/api/customers/` dan path publik sesuai sumber `reference/laravel/api.php` untuk implementasi utama.
- Response sukses BaseController: `{ "success": true, "message": "...", "data": ..., "status": 200 }`.
- Login admin: `id`, `name`, `email`, `role`, `menus`, `token`.
- Login customer: `id`, `username`, `email`, `token`.
- GORM untuk persistence; bearer JWT HS256 (token Go memiliki `typ=admin|customer`).
- Migrasi tabel admin-role-menu beserta 33 tabel aplikasi dan akun awal.
- Produk, brand, category, catalog, project, banner, promotion, press-release, contact, logo, made: endpoint umum dan resource projection awal.
- Upload file ke `UPLOAD_DIR` dan URL `/storage/...` dengan whitelist MIME.

**Belum teruji / ada perbedaan:** lihat `docs/KNOWN_GAPS.md`. Tidak ada klaim 100% parity. Sebelum mengganti Laravel, jalankan contract regression test terhadap FE dan data staging, termasuk file upload, authentication, pagination, pengecekan role dan setiap metode endpoint.

## Seed idempoten

Seeder membuat role `Super Admin` dan `Editor`, 15 menu yang namanya diambil dari `AdminSeeder.php`, menghubungkan seluruh menu ke Super Admin dan hanya Dashboard ke Editor, lalu membuat admin dengan role Super Admin. Seeder yang dijalankan ulang tidak mengubah password admin yang sudah ada. **Seeder tidak membuat customer dummy karena permintaan awal berfokus pada admin dan role.**

## Keamanan dan operasional

- Jangan masukkan `.env` atau password admin ke repo/git.
- Pastikan reverse proxy meneruskan `/api` dan `/storage`, serta set `APP_URL` ke public API origin.
- Aktifkan HTTPS dan isi `CORS_ALLOWED_ORIGINS` dengan origin frontend yang benar.
- Endpoint JWT lama yang tidak memiliki `typ` **ditolak secara sengaja** untuk menghindari cross-guard token confusion. Pengguna harus login ulang setelah cutover.
- SMTP harus dikonfigurasi untuk `forgot_password`, Google OAuth memerlukan `GOOGLE_CLIENT_ID` dan `GOOGLE_CLIENT_SECRET`.
- Untuk production, gunakan object storage dan persistent/distributed rate limiting, logging terstruktur, observability, backup, staging, dan contract tests.

## Verifikasi

- `gofmt -w $(find . -name '*.go')`: OK.
- `GO111MODULE=off go test ./internal/platform/config ./internal/platform/storage`: PASS.
- `go test ./...`: **TIDAK berhasil dieksekusi** karena akses dependency registry (`proxy.golang.org`) tidak tersedia di container pengerjaan. Compile keseluruhan, schema integrity dan FE compatibility **belum diverifikasi**.
