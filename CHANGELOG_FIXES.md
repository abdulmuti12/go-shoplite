# CHANGELOG_FIXES — API_BACKEND_GORMs

### Fix #3 — Checkout customer belum dapat membuat pesanan dari katalog

| Bidang | Detail |
| --- | --- |
| Tanggal | 2026-12-06 |
| File | checkout di application, repository GORM, dan httpapi; migrasi 0004; scripts/verify_checkout.py |
| Masalah | Customer belum bisa memesan produk melalui API Go. |
| Akar | Penyimpanan order, transaksi, alamat, dan stok belum terhubung dalam satu operasi customer. |
| Fix | Tambah checkout dan bukti dengan autentikasi customer, harga rupiah dari database, validasi alamat, penguncian stok, dan request ID yang dapat diulang tanpa pesanan ganda. Catatan harga dan alamat disimpan untuk bukti pesanan. |
| Verifikasi | go test ./... lulus. MariaDB terisolasi menghasilkan HTTP 201 dan 409 saat dua customer memesan satu unit terakhir, serta HTTP 201 dan 200 untuk satu request ID paralel. Uji rollback mempertahankan stok dan jumlah baris setelah insert transaksi dipaksa gagal. Uji Chrome mencatat dua unit Rp250.000 dan stok 3 menjadi 1. |
| Pelajaran | Kunci baris customer sebelum membaca request ID, lalu kunci produk saat validasi stok. Simpan alamat baru dan bukti dalam transaksi yang sama. |
| Log Keyword | customer-checkout, customer_checkouts, expected_unit_price, /api/customers/checkout |
| Deploy | ✅ LIVE lokal 2026-12-06. Migrasi 0004 pada golan-market dan health port 8080 HTTP 200. |

## Fix #2 — `/api/admins/edit-product/{id}` (dan semua route `*-edit` admin) return 500 `invalid field: table`

| | |
|---|---|
| **Tanggal** | 2026-12-03 |
| **File** | `internal/adapters/transport/httpapi/router.go` (register()), `internal/adapters/transport/httpapi/presenter.go` (detail product), `internal/adapters/transport/httpapi/router_test.go` (regression test) |
| **Masalah** | Klik "Edit" di `/dashboard/product` (admin panel) → `GET /api/admins/edit-product/{id}` 500, log backend: `db/usecase error: invalid field: table`. Ini bug laten, bukan efek feature `stock` — semua route `/api/admins/*-edit/{id}` (banner-edit, made-edit, brand-edit, edit-product, edit-promotion, edit-pressrelease, edit-project, edit-catalog, logo-edit, adminEdit) ter-register dengan `Table=""` (kosong). Saat `crud.go` memanggil `CRUD.Find(ctx, "", id)`, `crud.Definitions[""]` tidak ada → error `invalid field: table` → `handleError` → 500. |
| **Akar** | Saat route di-register (`h.add(...)` di `router.go`), field `Table` dibiarkan kosong untuk semua route khusus (bukan `h.resource()`), padahal `crud.go` action `edit`/`show` mengandalkan `route.Table` untuk tahu tabel mana yang harus di-`Find`. Tidak pernah ada test yang memverifikasi `Table` route-route ini bukan kosong, jadi bug-nya tidak ketahuan sampai admin panel (business-design) benar-benar dipakai. |
| **Fix** | (1) `router.go` — semua route `*-edit/{id}` kini me-register dengan `Table` yang benar (`admins`, `banner`, `made`, `brands`, `product`, `promotions`, `press_releases`, `projects`, `catalogs`, `logos`). (2) `presenter.go` — `detail` case `product` kini juga memetakan `size` & `brand_link` untuk semua path admin (sebelumnya hanya jalan untuk path publik `/api/product/` & `/api/customers/product/`), supaya form edit admin punya data yang sama lengkap dengan detail publik. (3) `router_test.go` — test baru `TestAdminEditRoutesCarryTable` mengunci setiap route `*-edit` memiliki `Table` & `Action="edit"` yang benar, agar regresi semacam ini tidak terulang tanpa ketahuan. |
| **Verifikasi** | `PENDING` — belum bisa dijalankan di sesi ini (Bash terkunci auto mode). Perintah: `go test ./internal/adapters/transport/httpapi/` lalu restart API & coba klik Edit di admin panel. |
| **Pelajaran** | Route khusus yang di-register manual (di luar `h.resource()`) tidak pernah terikat sama ketat-nya dengan route CRUD standar; setiap kali menambah action baru (seperti `edit`) di `crud.go`, semua route yang memanggil action itu harus dicek apakah `Table`-nya terisi. Tambahkan test router untuk setiap route baru, jangan hanya `TestCriticalRoutesRegistered` yang cek existence saja. |
| **Log Keyword** | edit-product 500, invalid field table, router Table empty, *-edit routes, presenter size brand_link admin |

## Fix #1 — Skalabilitas backend ecommerce: router index, cache master data, dashboard N+1, rate limit, observability

| | |
|---|---|
| **Tanggal** | 2026-11-05 |
| **File** | `internal/platform/cache/cache.go` (baru), `internal/platform/observability/middleware.go` (baru), `internal/adapters/transport/httpapi/router.go`, `internal/adapters/transport/httpapi/special.go`, `internal/adapters/transport/httpapi/crud.go`, `internal/adapters/repository/gormrepo/records.go`, `internal/application/crud/service.go`, `internal/domain/ports/repository.go`, `internal/platform/config/config.go`, `internal/platform/database/mysql.go`, `cmd/api/main.go`, `fe-admin-ecommerce/lib/api.ts` (baru), `fe-admin-ecommerce/app/login/page.tsx`, `fe-admin-ecommerce/app/dashboard/customers/page.tsx`, `fe-admin-ecommerce/app/dashboard/material/page.tsx`, `fe-admin-ecommerce/app/dashboard/category/page.tsx` |
| **Masalah** | 6 risiko skala: (1) router linear O(N) per request, (2) `Repo.All` ambil semua baris tanpa limit untuk endpoint publik, (3) tanpa cache sama sekali, (4) dashboard N+1 (6 query terpisah), (5) tanpa observability/rate-limiting, (6) file upload hanya di storage lokal 1-instance |
| **Akar** | Kode di-port dari Laravel tanpa desain skalabilitas. `special.go` memanggil `Repo.All` tanpa limit. `router.go` memindai semua route per request. `dashboard` memanggil `CRUD.List` 6× |
| **Fix** | (1) Pre-indexed `byMethod` map di `router.go` — setiap request hanya memindai route untuk method-nya. (2) `press-release` dan `project-list` di ganti dari `Repo.All` (tanpa limit) ke `Repo.List` dengan `PerPage: 3/6` (LIMIT di SQL, bukan load-all-then-slice). (3) In-memory `Cache` baru (TTL, invalidate on write). Master data (`brands`, `category`, `menus`, `roles`, `made`), `home-banner`, `customer-promotion`, `press-release`, `project-list`, dan `dashboard` sekarang di-cache. (4) Dashboard N+1 diganti: 6× `CRUD.List` → 6× `CRUD.Count` (1 COUNT per tabel, lebih murah daripada fetch 1 baris lalu baca `Total`). (5) Per-IP token-bucket rate limiter (login/register 5× burst factor), request logger, `/healthz` endpoint. (6) DB pool size kini bisa dikonfigurasi via env; `OpenWithPool` dipanggil dari `main.go` |
| **Verifikasi** | `go build ./...` ✓ · `go vet ./...` ✓ · `go test ./...` ✓ · `npx next build` ✓ (16 route, semua static) |
| **Pelajaran** | `Repo.All` tanpa limit + load-all-then-slice adalah pola tersembunyi yang membuat traffic ecommerce publik lebih berat dari seharusnya. Ganti selalu ke `Repo.List(PerPage: N)` untuk endpoint publik. |
| **Log Keyword** | router byMethod, cache master, dashboard COUNT, rate limiter, healthz, press-release limit, project-list limit, invalidateTable, NEXT_PUBLIC_API_URL fallback :8080 |
