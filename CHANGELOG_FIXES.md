# CHANGELOG_FIXES — API_BACKEND_GORMs

### Fix #12 — Pesanan pasca-checkout punya status dan pelepasan stok

| Item | Detail |
|---|---|
| Tanggal | 2026-12-14 |
| File | `migrations/0011_checkout_lifecycle.up.sql`, checkout, transaksi, dan pekerja kedaluwarsa |
| Masalah | Checkout memotong stok untuk reservasi, tanpa proses melepasnya saat pesanan batal atau kedaluwarsa. Resi dan refund juga belum tercatat. |
| Akar | Transaksi hanya mendukung konfirmasi pembayaran. Tidak ada tenggat ataupun aturan transisi setelah pembayaran. |
| Fix | Reservasi checkout baru berlaku 24 jam. Pembatalan dan expiry melepas stok secara atomik. Pengiriman menyimpan kurir dan resi. Refund manual sebelum kirim melepas stok, sedangkan refund setelah kirim hanya melepas stok jika barang sudah kembali. |
| Verifikasi | Go test lulus. Fixture dua produk membuktikan checkout yang lewat tenggat menolak pembayaran, pekerja mengembalikan stok, race konfirmasi dan cancel menghasilkan HTTP 200 dan 409, serta kegagalan update stok produk kedua membatalkan perubahan pada produk pertama. |
| Pelajaran | Terapkan penguncian transaksi dan urutan produk yang sama untuk checkout dan pengembalian stok. Gunakan alias SQL `line_count`; alias `lines` ditolak MariaDB. |
| Log Keyword | `payment_due_at`, `expire pending orders`, `fulfillment`, `return_received` |
| Deploy | Migrasi 0011 dan API 8080 aktif di XAMPP lokal. Checkout lama tidak diberi tenggat otomatis. |

### Fix #11 — Riwayat checkout dapat diambil berdasarkan akun

| Item | Detail |
|---|---|
| Tanggal | 2026-12-14 |
| File | API customer, repository checkout, dan dokumentasi customer |
| Masalah | Customer kehilangan daftar pesanan ketika pindah perangkat atau menghapus data browser. |
| Akar | Backend hanya menyediakan bukti per request ID dari browser. |
| Fix | Tambah GET `/api/customers/orders` dengan JWT. Ambil checkout milik akun, gabungkan dengan status pembayaran terkini, dan tampilkan 10 pesanan per halaman. |
| Verifikasi | Tes Go lulus. Database uji mencatat 12 checkout dalam halaman berukuran 10 dan 2. Akun lain hanya melihat pesanannya sendiri dan mendapat HTTP 404 jika membuka bukti milik akun pertama. Endpoint tanpa sesi mengembalikan HTTP 401. |
| Pelajaran | Riwayat bersumber dari catatan checkout milik akun dan status dari transaksi pembayaran. |
| Log Keyword | `checkout-history`, `customer_checkouts`, `/api/customers/orders` |
| Deploy | API XAMPP lokal diperbarui pada port 8080. Skema yang sudah ada dipakai. |

### Fix #10 — Simpan ongkir dan total transaksi final

| Item | Detail |
|---|---|
| Tanggal | 2026-12-14 |
| File | `internal/application/checkout/checkout.go`, `gormrepo/checkout.go`, presenter, `migrations/0010_transaction_shipping.*`, test checkout |
| Masalah | `total_payment` hanya berisi subtotal produk walaupun checkout frontend sudah menghitung ongkir KiriminAja. |
| Akar | Input checkout tidak memiliki field ongkir dan tabel transaction belum menyimpan pilihan kurir/biaya. |
| Fix | Tambah kolom snapshot ongkir, validasi biaya dan batas total, simpan kurir/layanan/ETA, serta hitung `total_payment = subtotal + shipping_cost` di backend. View pembayaran diperbarui setelah kolom baru dibuat agar urutan migrasi aman. |
| Verifikasi | `go test ./...`, `go test -race ./...`, `go vet ./...` lulus; test repository membuktikan subtotal Rp400.000 + ongkir Rp18.000 menghasilkan transaksi Rp418.000 dan migrasi memakai kolom setelah `ALTER TABLE`. |
| Pelajaran | Nilai transaksi final harus dihitung server-side; browser hanya mengirim pilihan pengiriman yang sudah dipilih. |
| Log Keyword | `shipping_cost`, `total_payment`, `checkout_payments`, `0010_transaction_shipping` |
| Deploy | ✅ LIVE lokal 2026-12-14; migrasi 0010 diterapkan dan API port 8080 direstart. |

### Fix #9 — Satu checkout membuat satu pembayaran

| Item | Detail |
|---|---|
| Tanggal | 2026-12-10 |
| File | `migrations/0009_checkout_transaction_items.up.sql`, `gormrepo/checkout.go`, `gormrepo/transaction.go`, `httpapi/presenter.go` |
| Masalah | Admin harus mengonfirmasi satu pembayaran per produk walaupun customer menyelesaikan checkout sekali. |
| Akar | Checkout menyimpan transaksi untuk setiap baris order dan daftar admin membaca baris tersebut langsung. |
| Fix | Simpan satu pembayaran untuk checkout baru. Hubungkan setiap baris order ke pembayaran, kelompokkan pembayaran lama melalui relasi yang berasal dari bukti checkout, dan konfirmasi seluruh sisa dalam satu operasi. Gunakan nama dan harga dari bukti pembelian. |
| Verifikasi | Tiga produk menghasilkan satu pembayaran Rp400.000. Dua konfirmasi bersamaan menghasilkan HTTP 200 dan 409. Checkout lama yang dibayar sebagian hanya menyisakan Rp310.000 untuk dikonfirmasi. Daftar lokal menampilkan 4 transaksi dari 6 baris historis dengan total nominal yang sama. |
| Pelajaran | Pisahkan rincian barang dari pembayaran dan serialkan konfirmasi pada baris pembayaran induk. |
| Log Keyword | `checkout_transaction_orders`, `checkout_payments`, `amount_waiting` |
| Deploy | Migrasi 0009 dan API 8080 aktif di XAMPP lokal. |

### Fix #8 — Receipt checkout memakai status pembayaran transaksi terbaru

| Item | Detail |
|---|---|
| Tanggal | 2026-12-09 |
| File | `internal/adapters/repository/gormrepo/checkout.go` |
| Masalah | Receipt customer tetap mengembalikan `waiting-payment` setelah `transaction.payment_status` berubah. |
| Akar | `Receipt` hanya melakukan unmarshal `customer_checkouts.receipt_json`, yaitu snapshot immutable saat checkout dibuat. |
| Fix | Setelah memvalidasi receipt milik customer, baca `payment_status` berdasarkan `transaction_id` tepercaya dan timpa nilai snapshot sebelum respons dikirim. |
| Verifikasi | Seluruh test Go lulus. Test database read-only memeriksa 3 receipt: 3/3 snapshot terbukti tertinggal dan 3/3 hasil `Receipt` sama dengan status transaksi terbaru. Binary berhasil dibangun dan API lokal aktif kembali di port 8080. |
| Pelajaran | Snapshot cocok untuk rincian harga/alamat, tetapi state mutable seperti pembayaran harus di-refresh dari tabel sumber. Relasi transaksi harus berasal dari record checkout terotorisasi, bukan ID dari client. |
| Log Keyword | `receipt-payment-refresh`, `customer_checkouts.transaction_id`, `stale receipt_json`, `payment_status` |
| Deploy | ✅ LIVE lokal 2026-12-09; API direstart dengan binary terverifikasi. |

### Fix #7 — Diskon produk dipakai oleh katalog dan transaksi

| Item | Detail |
|---|---|
| Tanggal | 2026-12-06 |
| File | `migrations/0006_product_discount.up.sql`, `internal/domain/entity/product_price.go`, API produk dan checkout |
| Masalah | Produk belum menyimpan persentase diskon. Checkout memakai harga awal. |
| Akar | Katalog dan transaksi hanya membaca kolom `price`. |
| Fix | Tambahkan `discount_percent` 0–100 dengan dua angka desimal. Pakai perhitungan rupiah yang sama di katalog dan checkout. Pertahankan harga serta stok ketika field tersebut dilewati pada edit produk. |
| Verifikasi | 22 pemeriksaan HTTP fixture dan seluruh tes Go lulus. Diskon 25% untuk harga awal Rp100.002 mencatat Rp75.002 per unit dan Rp150.004 untuk dua unit. Harga lama ditolak dengan 409, diskon 100% mencatat Rp0, dua produk pra-migrasi tetap berdiskon 0%. |
| Pelajaran | Hitung harga jual dari data produk di bawah lock checkout dan simpan harga hasil perhitungan pada bukti. Harga nol harus dikonfirmasi secara eksplisit. |
| Log Keyword | `0006_product_discount`, `discount_percent`, `sale_price` |
| Deploy | Migrasi dan API diverifikasi di XAMPP lokal. |

### Fix #6 — Checkout keranjang memproses beberapa produk secara atomik

| Bidang | Detail |
| --- | --- |
| Tanggal | 2026-12-06 |
| File | internal/application/checkout, internal/adapters/repository/gormrepo/checkout.go, docs/CUSTOMER_API.md |
| Masalah | Endpoint checkout hanya bisa menyimpan satu produk per permintaan. |
| Akar | Input dan bukti Fix #3 memakai field satu produk, sementara frontend keranjang perlu menyimpan beberapa produk bersama. |
| Fix | Tambahkan items opsional, periksa semua harga dan stok, kunci produk menurut ID, lalu simpan baris order legacy dan bukti gabungan dalam satu transaksi. |
| Verifikasi | Dua produk berhasil HTTP 201 dengan subtotal Rp425.000. Retry urutan terbalik HTTP 200 dan jumlah order tetap 2. Uji stok dan harga HTTP 409. Kegagalan pada item kedua HTTP 500 mempertahankan stok 7 dan 8 tanpa menyimpan order atau alamat. Checkout satu produk masih HTTP 201. |
| Pelajaran | Pertahankan hasil marshal format lama untuk hash idempotensi, dan validasi batas total gabungan sebelum menulis. |
| Log Keyword | customer-cart, checkout items, customer_checkouts |
| Deploy | ✅ LIVE lokal 2026-12-06. Go port 8080 lulus health check. |

### Fix #5 — Endpoint edit untuk alamat customer yang sudah tersimpan

| Bidang | Detail |
| --- | --- |
| Tanggal | 2026-12-06 |
| File | customer_address.go di handler dan repository, router, ports, dan docs/CUSTOMER_API.md |
| Masalah | Customer belum bisa mengubah alamat tersimpan. |
| Akar | API sebelumnya hanya melayani tampil, tambah, dan hapus alamat. |
| Fix | Tambah update-address berbasis JWT. Scope query dengan user_id dan ID alamat. Gunakan satu transaksi untuk tambah/edit dan pergantian utama. Jika wilayah tidak dipilih ulang, gunakan data wilayah dari alamat tersimpan. |
| Verifikasi | go test ./... lulus. Edit pemilik HTTP 200, edit lintas akun 404, tanpa sesi 401, wilayah salah 422. Dua update paralel menyisakan 1 alamat utama. Kegagalan simpan mengembalikan 500 dan mempertahankan alamat utama semula. Alamat manual checkout bisa diedit, bukti lama tetap menampilkan alamat saat checkout. |
| Pelajaran | GORM menambahkan filter ID saat Take menerima struct dengan primary key terisi. Dalam tes awal pemilik mendapat 404. Gunakan struct terpisah untuk mengambil customer dan alamat, lalu tes dengan dua ID berbeda. |
| Log Keyword | update-address, SaveCustomerAddress, customer address not found |
| Deploy | ✅ LIVE lokal 2026-12-06. Backend :8080 sehat dan edit tanpa sesi HTTP 401. |

### Fix #4 — Katalog alamat customer kosong karena data wilayah belum diimpor

| Bidang | Detail |
| --- | --- |
| Tanggal | 2026-12-06 |
| File | cmd/import-regions, internal/application/regions, repository dan handler wilayah, migrasi 0005 |
| Masalah | Endpoint wilayah customer lokal mengembalikan daftar provinsi kosong. |
| Akar | Skema memiliki tabel master tetapi belum memiliki dataset wilayah. Kode sumber Emsifa bertitik tidak cocok dengan kolom INT legacy. |
| Fix | Impor sumber Emsifa v2 ke emsifa_regions dengan kode bertitik dan ID internal stabil. Backend memeriksa hierarki, mengambil nama kanonis, dan memvalidasi kode pos saat menyimpan alamat. |
| Verifikasi | go test ./... lulus. Dua kali impor di MariaDB sementara mempertahankan 91.599 wilayah dan 83.762 kode pos. API menghasilkan HTTP 422 untuk hierarki silang atau kode pos salah. Chrome menyimpan Sukarasa dengan kode pos 40152. |
| Pelajaran | Parse seluruh blok INSERT dari dump upstream tanpa menjalankan SQL eksternal. Cocokkan data sampel dengan JSON terbitan Emsifa. |
| Log Keyword | customer-emsifa-regions, emsifa_regions, get-postal-code |
| Deploy | ✅ LIVE lokal 2026-12-06. Migrasi 0005 dan 91.599 wilayah aktif terverifikasi di golan-market. |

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
