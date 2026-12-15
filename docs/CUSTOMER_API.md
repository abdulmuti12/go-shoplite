# API Customer Go Shoplite

Panduan ini mengikuti router dan handler Go di workspace. Contoh memakai base URL `http://localhost:8080`. Tambahkan path lengkap pada tabel ke base URL API di tiap environment. Jika frontend berjalan di origin berbeda, daftarkan origin tersebut di `CORS_ALLOWED_ORIGINS`, misalnya `http://localhost:3000`.

Kirim `Accept: application/json`. Untuk `POST` pada panduan ini, kirim `Content-Type: application/json` dengan body berupa objek JSON. Endpoint bertanda **JWT** memerlukan header `Authorization: Bearer <data.token>` dari autentikasi customer. JWT berlaku 60 menit secara default dan dapat dikonfigurasi melalui `JWT_TTL_MINUTES`.

## Daftar endpoint

### Autentikasi dan profil

| Method | Endpoint | Akses | Request | Respons sukses di `data` |
|---|---|---|---|---|
| `POST` | `/api/customers/register` | Publik | `name`, `email`, `phone_number`, `password`, `confirm_password`, `full_name` opsional | `{id, username, email, token}` |
| `POST` | `/api/customers/login-customer` | Publik | `email`, `password` | `{id, username, email, token}` |
| `POST` | `/api/customers/social-register-auth` | Publik | `provider: google`, `id_token` atau `code`, `phone_number` opsional | `{id, username, email, provider, token}` |
| `POST` | `/api/customers/social-login` | Publik | `provider: google`, `id_token` | `{id, username, email, provider, token}` |
| `GET` | `/api/customers/me` | JWT | — | `{id, name, full_name, email, phone_number, avatar, provider, email_verified_at, status}` |
| `GET` | `/api/customers/customer-data/{id}` | JWT | ID customer yang sedang login | `{id, name, full_name, email, phone_number, status}` |
| `POST` | `/api/customers/change-password` | JWT | `old_password`, `new_password`, `confirm_password` | `null` |
| `POST` | `/api/customers/logout` | JWT | `{}` | `null` |

### Katalog dan konten

| Method | Endpoint | Akses | Request | Respons sukses di `data` |
|---|---|---|---|---|
| `GET` | `/api/product` atau `/api/customers/product` | Publik | `page`, filter produk opsional | Pagination dengan 12 produk per halaman sebelum penyaringan stok dan harga |
| `GET` | `/api/product/{id}` atau `/api/customers/product/{id}` | Publik | ID produk | `{general: ProductDetail}` |
| `GET` | `/api/project` atau `/api/customers/project` | Publik | `page` opsional | Pagination proyek, 9 per halaman |
| `GET` | `/api/project/{id}` atau `/api/customers/project/{id}` | Publik | ID proyek | `{general: ProjectDetail}` |
| `GET` | `/api/customers/project/list` | JWT | — | Array baris proyek dengan filter `select=true`, maksimal 6 |
| `GET` | `/api/press` | Publik | `page` opsional | Pagination berita, 12 per halaman |
| `GET` | `/api/press/{id}` | Publik | ID berita | `{general: PressDetail}` |
| `GET` | `/api/press-release` | Publik | — | Array baris berita, maksimal 3 terbaru berdasarkan `id` |
| `GET` | `/api/home-banner` | Publik | — | `[{src, alt, type, title, subtitle, description, tag}]` |
| `GET` | `/api/customer-promotion` | Publik | — | `{id, name, description, file}` atau `null` |
| `GET` | `/api/part-brand` | Publik | — | `[{id, name}]` |
| `GET` | `/api/part-category` | Publik | — | `[{id, name}]` |
| `GET` | `/api/part-color` | Publik | — | `[{color}]`, misalnya `[{"color":"Black"}]` |
| `GET` | `/api/part-type-product` | Publik | — | Array string, misalnya `["Custom Made", "Pre Order", "Limited Edition", "Sales Stock", "Ready Stock"]` |
| `GET` | `/api/admins/active-logo` | Publik | — | `{id, description, image, is_active}` atau `null` |

Pada daftar dan detail produk, `price` adalah harga awal dalam rupiah, `discount_percent` adalah persen diskon, dan `sale_price` adalah harga jual per unit setelah pembulatan ke rupiah terdekat. Admin dapat mengisi `discount_percent` pada tambah atau edit produk dengan nilai 0–100 dan maksimal dua angka desimal. Gunakan 0 untuk menonaktifkan diskon. Produk lama mendapat nilai awal 0 dari migrasi `0006_product_discount.up.sql`.

### Wilayah dan alamat

| Method | Endpoint | Akses | Body JSON | Respons sukses di `data` |
|---|---|---|---|---|
| `GET` | `/api/customers/get-province` | JWT | — | `[{prov_id, prov_name}]` |
| `POST` | `/api/customers/get-city` | JWT | `{"prov_id":31}` | `[{city_id, city_name, prov_id}]` |
| `POST` | `/api/customers/get-districts` | JWT | `{"city_id":3171}` | `[{dis_id, dis_name, city_id}]` |
| `POST` | `/api/customers/get-subdistrict` | JWT | `{"dis_id":3171060}` | `[{subdis_id, subdis_name, dis_id}]` |
| `POST` | `/api/customers/get-postal-code` | JWT | `{"prov_id":31,"city_id":3171,"dis_id":3171060,"subdis_id":3171060001}` | `{postal_id, postal_code, prov_id, city_id, dis_id, subdis_id}` atau `null` |
| `POST` | `/api/customers/create-address` | JWT | Objek alamat seperti contoh di bawah | Objek alamat yang disimpan, termasuk `id` dan `user_id` |
| `GET` | `/api/customers/get-addresses` | JWT | — | Array alamat milik customer yang sedang login |
| `POST` | `/api/customers/update-address` | JWT | `id`, nama penerima, telepon, dan alamat lengkap. Wilayah, detail alamat dan status utama opsional | Objek alamat yang diperbarui |
| `POST` | `/api/customers/delete-address` | JWT | `{"id":17}` | `null` |

### Form publik dan cek koneksi

| Method | Endpoint | Akses | Body JSON | Respons sukses |
|---|---|---|---|---|
| `POST` | `/api/contact-us` atau `/api/customers/contact-us` | Publik | Wajib `name` dan `email`. Opsional `phone_number` dan `description`. | `200`, `data` berisi baris kontak tersimpan dengan `id` dan timestamp |
| `POST` | `/api/email-subscriber` atau `/api/customers/email-subscriber` | Publik | `{"email":"rani@example.com"}` | `201`, `{status: true, message, data}`. `data` berisi `id`, `email`, `created_at`, `updated_at` |
| `GET` | `/api/check-route` atau `/api/customers/check-route` | Publik | — | `200`, string JSON `"ok"` |

`GET /api/customers/contact_us/{id}` adalah rute lama yang memerlukan JWT dan mengembalikan `404`. Gunakan `POST /api/customers/contact-us` untuk mengirim form kontak.

```json
{"name":"Rani Putri","email":"rani@example.com","phone_number":"081234567890","description":"Apakah produk ini tersedia?"}
```

## Format respons

Sebagian besar endpoint sukses mengembalikan HTTP `200` dengan envelope berikut. Contoh untuk `POST /api/customers/logout`.

```json
{
  "success": true,
  "message": "Logout berhasil",
  "data": null,
  "status": 200
}
```

Format error standar memiliki `success: false`, `message`, `error`, dan `status`. Gunakan status HTTP untuk menentukan tindakan di frontend karena beberapa endpoint memakai bentuk body yang berbeda.

| HTTP | Kondisi dan bentuk body |
|---|---|
| `400` | Email subscriber invalid atau sudah terdaftar mengembalikan `{error: {email: ["Invalid email"]}}` atau `{error: {email: ["Email already exists"]}}`. |
| `401` | Token ditolak, kredensial salah, kata sandi lama salah, atau data tertentu tidak ditemukan. Login password yang gagal mengembalikan `{success: false, message: "Invalid credentials"}`. |
| `403` | `customer-data/{id}` menemukan profil yang diminta, tetapi profil tersebut milik customer lain. |
| `404` | Path atau method tidak terdaftar, ID pada path tidak valid, atau rute kontak lama dipanggil. |
| `409` | Data duplikat. Registrasi menambahkan `errors` per field dan `duplicate_fields`, misalnya `["email"]`. |
| `422` | Body JSON tidak valid atau validasi field gagal pada sebagian besar endpoint. |
| `429` | Rate limit. Body berisi `success`, `error`, dan `message`. Server mengirim `Retry-After: 1`. |
| `500` | Server gagal memproses request. |

Khusus untuk `401` dari pencarian resource, cek juga `error`. Nilai `"Data tidak ditemukan"` berarti resource tidak ada. Pada penghapusan alamat, `"Not Found"` berarti alamat tidak ditemukan atau bukan milik customer tersebut.

## Contoh autentikasi

Body `POST /api/customers/register`. `name`, email valid, dan `phone_number` wajib. Nomor telepon maksimal 15 karakter. `password` dan `confirm_password` harus sama dengan panjang kata sandi minimal 6. `full_name` memakai `name` jika kosong.

```json
{
  "name": "Rani",
  "full_name": "Rani Putri",
  "email": "rani@example.com",
  "phone_number": "081234567890",
  "password": "contoh-password",
  "confirm_password": "contoh-password"
}
```

Body `POST /api/customers/login-customer`.

```json
{"email":"rani@example.com","password":"contoh-password"}
```

Contoh respons login. Registrasi memakai struktur `data` yang sama. Login dan registrasi Google menambahkan `data.provider` dengan nilai `"google"`.

```json
{
  "success": true,
  "message": "Login Success",
  "data": {
    "id": 42,
    "username": "Rani",
    "email": "rani@example.com",
    "token": "<jwt-customer>"
  },
  "status": 200
}
```

Pakai token itu untuk memuat profil dan fitur yang memerlukan sesi. `avatar`, `provider`, `email_verified_at`, dan `status` pada profil bisa bernilai `null`.

```bash
curl http://localhost:8080/api/customers/me \
  -H 'Accept: application/json' \
  -H 'Authorization: Bearer <jwt-customer>'
```

Untuk Google, kirim `{"provider":"google","id_token":"<google-id-token>"}` ke `social-register-auth` untuk membuat akun atau mendapatkan token aplikasi, dan ke `social-login` untuk akun yang sudah ada. Backend memvalidasi token dengan `GOOGLE_CLIENT_ID`. Jika menggunakan `code` pada `social-register-auth`, backend menukarnya dengan `GOOGLE_CLIENT_SECRET` dan `redirect_uri=postmessage`.

Untuk mengganti kata sandi, kirim `{"old_password":"contoh-password","new_password":"contoh-password-baru","confirm_password":"contoh-password-baru"}`. Untuk logout, kirim `{}` dengan JWT yang aktif. Server mencabut token tersebut ketika logout berhasil.

## Contoh katalog

`GET /api/product?page=1&name=kursi&category_id=7` memuat produk aktif. Filter yang umum dipakai adalah `name`, `sku_product`, `brand_id`, `category_id`, `product_type`, dan `color`. Filter ini memakai pencocokan sebagian, termasuk `brand_id` dan `category_id`. Produk diurutkan berdasarkan `id` menurun.

```json
{
  "success": true,
  "message": "Success Load Data",
  "data": {
    "data": [
      {
        "id": 1234567,
        "name": "Kursi Rotan",
        "sku_product": "KRS-01",
        "stock": 8,
        "price": 1250000,
        "category": "Kursi",
        "product_type": "Ready Stock",
        "status": "active",
        "brand": "Studio Rotan",
        "mades": [{"id": 3, "name": "Rotan"}],
        "image1": "http://localhost:8080/storage/product/kursi.webp"
      }
    ],
    "current_page": 1,
    "per_page": 12,
    "total": 1,
    "last_page": 1,
    "from": 1,
    "to": 1,
    "path": "http://localhost:8080/api/product",
    "first_page_url": "http://localhost:8080/api/product?page=1",
    "last_page_url": "http://localhost:8080/api/product?page=1",
    "prev_page_url": null,
    "next_page_url": null
  },
  "status": 200
}
```

- Baca item dari `response.data.data`. Untuk berpindah halaman, kirim `page` baru dengan filter yang sama karena tautan pagination hanya membawa `page`. Query `raw=true` atau `raw=1` mengembalikan `data: {data: [...]}` tanpa metadata halaman.
- `price` adalah bilangan bulat dalam rupiah dan `stock` adalah jumlah unit. Kolom tersebut berasal dari migrasi `0002_product_stock` dan `0003_product_price`. Daftar produk menyaring `price > 0` dan `stock > 0` setelah pagination, sehingga halaman bisa kosong meskipun `current_page < last_page`. `total` dihitung sebelum penyaringan harga dan stok.
- `GET /api/product/1234567` dan aliasnya membungkus produk pada `response.data.general`. Detail membawa field baris daftar serta `description`, `dimention`, `color`, `size`, `image2` sampai `image6`, `created_at`, dan `updated_at`. `brand_link` hanya dikirim ketika brand ditemukan. `recomended_products` adalah array hingga 4 item `{id, name, image1, brand}`. Ejaan `dimention` dan `recomended_products` mengikuti API.
- Detail dan rekomendasi dapat memuat produk yang tidak tampil di daftar. Untuk tombol tambah ke keranjang di UI, periksa `status`, `price`, dan `stock` dari detail produk. Item rekomendasi hanya memuat ringkasan.

## Bentuk konten lainnya

| Konten | Field dan catatan untuk UI |
|---|---|
| Proyek | Daftar memuat `id`, `name`, `brand_id`, `brand`, `description`, `note`, `type`, `category`, `architect`, `location`, `photo_created`, `select`, `file` sampai `file10`, `designer`, `project_time`, dan timestamp. Detail di `data.general` memakai field yang sama tanpa `brand_id` dan mengubah file menjadi URL. `project/list` mengembalikan baris database langsung. |
| Berita | Daftar dan detail memuat `id`, `name`, `description`, `type`, `brand`, `status`, `file` sampai `file5`, `press_release_date`, dan timestamp. Detail dibungkus di `data.general`. `press-release` mengembalikan baris database langsung dengan `brand_id`. |
| Banner, promo, dan logo | Banner memakai `src` untuk media, promo memakai `file`, dan logo memakai `image`. Promo atau logo dapat berisi `data: null`. |

URL aset yang dibentuk backend memakai `APP_URL` dan prefix `/storage/`, kecuali nilai yang sudah berupa URL absolut. Field yang dikembalikan langsung dari database, seperti `file` pada promo dan `file2` sampai `file5` pada berita, dapat berisi path relatif atau `null`.

## Contoh pengisian alamat

Urutan pilihan wilayah di UI adalah provinsi → kota → kecamatan → kelurahan → kode pos. Kirim ID dari respons langkah sebelumnya. Contoh ID di tabel bersifat ilustratif. Opsi wilayah kosong dikembalikan sebagai array kosong, sedangkan kode pos yang tidak ditemukan dikembalikan sebagai `null`. Database baru perlu data master wilayah dan kode pos agar pilihan tersedia. Migrasi membuat tabelnya dan seeder bawaan mengisi data admin.

Body `POST /api/customers/create-address`.

```json
{
  "recipient_name": "Rani Putri",
  "phone": "081234567890",
  "address_line": "Jl. Contoh No. 10",
  "address_detail": "Rumah pagar hitam",
  "province_id": 31,
  "province_name": "DKI Jakarta",
  "city_id": 3171,
  "city_name": "Jakarta Selatan",
  "district_id": 3171060,
  "district_name": "Kebayoran Baru",
  "subdistrict_id": 3171060001,
  "subdistrict_name": "Contoh Kelurahan",
  "postal_code": "12110",
  "is_default": true
}
```

`address_detail` dan `is_default` opsional. Simpan `postal_code` sebagai string pada payload alamat. Backend mengambil `user_id` dari JWT. `is_default: true` menghapus tanda default dari alamat sebelumnya. Respons daftar berasal dari database, sehingga `is_default` bisa tampil sebagai angka `0` atau `1`.

Untuk mengedit alamat tersimpan, kirim `id`, `recipient_name`, `phone`, dan `address_line` ke `POST /api/customers/update-address`. Sertakan keempat ID wilayah dan kode pos jika mengganti wilayah. Jika field wilayah dilewati, Go memakai wilayah serta kode pos asli, termasuk pada alamat dari checkout. Gunakan `address_detail: ""` untuk mengosongkan detail atau `is_default: false` untuk mencabut status utama. ID alamat yang hilang atau milik akun lain mengembalikan HTTP 404.

### Data wilayah Emsifa v2

Migrasi `0005_emsifa_regions.up.sql` menyiapkan katalog wilayah lokal. Impor menggunakan sumber wilayah dan kode pos dari [workflow publikasi Emsifa](https://github.com/emsifa/api-wilayah-indonesia/blob/master/.github/workflows/deploy.yml#L36-L43).

```sh
go run ./cmd/migrate
go run ./cmd/import-regions
```

Untuk memeriksa sumber sebelum menyimpan, jalankan `go run ./cmd/import-regions -check`. Opsi `-regions /path/wilayah.sql -postal /path/wilayah_kodepos.sql` menerima salinan lokal dari dua sumber yang sama. Importer membaca tuple sebagai data dan menggunakan parameter SQL saat menyimpan. Pengulangan impor memperbarui katalog dalam satu transaksi. Kode Emsifa lama dinonaktifkan untuk pilihan baru ketika hilang dari sumber.

Endpoint wilayah mempertahankan nama field ID numerik internal dan mengirim `code` Emsifa bertitik pada hasil impor. Gunakan ID numerik yang dikembalikan endpoint untuk permintaan berikutnya dan saat menyimpan alamat. Go memeriksa hubungan antara semua level pilihan dan mengambil nama dari katalog. `get-postal-code` mengembalikan kode pos sebagai string jika tersedia, atau `data: null` bila wilayah valid dan belum memiliki kode pos. Untuk wilayah seperti itu, `create-address` menerima kode pos manual berisi lima digit. Nama dan kode pos pada alamat yang sudah tersimpan tetap dapat dibaca.

## Cakupan integrasi

Frontend bisa memuat katalog dan konten publik sebelum login. Setelah login atau registrasi, gunakan `/api/customers/me` untuk memuat profil dan endpoint wilayah untuk membangun form alamat.

## Checkout produk

Terapkan migrasi sampai `0010_transaction_shipping.up.sql` sebelum menjalankan versi ini. Hentikan penulisan checkout versi lama selama migrasi agar semua pembayaran per item yang lama tercakup. Checkout membutuhkan JWT customer aktif dan membuat satu pembayaran untuk seluruh produk yang dikonfirmasi bersama. Ongkos kirim yang dipilih customer disimpan pada transaksi dan masuk ke total pembayaran; jika provider belum dikonfigurasi, development dapat memakai ongkir Rp0 bertanda fallback.

| Metode | Endpoint | Respons sukses |
| --- | --- | --- |
| POST | `/api/customers/checkout` | HTTP 201 saat pesanan dibuat dan HTTP 200 untuk pengulangan permintaan yang sama. |
| GET | `/api/customers/checkout/{request_id}` | HTTP 200 dengan bukti pesanan milik customer yang terautentikasi. |
| GET | `/api/customers/orders?page=1` | HTTP 200 dengan riwayat checkout untuk akun dari JWT. `data` berisi `orders`, `page`, dan `has_more`. Riwayat diurutkan dari terbaru, 10 pesanan per halaman. |

Riwayat memuat kode transaksi, rincian item, total, dan status pembayaran terkini. Gunakan `request_id` dari setiap entri untuk membuka bukti pesanan. Akun tanpa checkout menerima `orders: []`.

Kirim satu dari `address_id` milik customer atau `shipping_address` baru. Alamat baru disimpan saat pesanan berhasil dibuat. Gunakan UUID baru untuk setiap pesanan dan pertahankan UUID serta isi request yang sama saat pengiriman ulang.

```json
{
  "request_id": "9a8e914a-6337-4ffb-8a8b-ce01c32df630",
  "product_id": 1234567,
  "quantity": 2,
  "expected_unit_price": 150000,
  "shipping_address": {
    "recipient_name": "Rani",
    "phone": "081234567890",
    "address_line": "Jl. Contoh No. 10",
    "city": "Bandung",
    "province": "Jawa Barat",
    "postal_code": "40111"
  }
}
```

Respons `data` berisi `request_id`, `order_code`, `transaction_code`, `product_name`, `quantity`, `unit_price`, `subtotal`, `shipping_cost`, `shipping_courier`, `shipping_service`, `shipping_service_name`, `shipping_etd`, `total_payment`, `status` dengan nilai awal `pending`, dan salinan `shipping_address`. Server menghitung subtotal dalam rupiah dari harga produk di database lalu menghitung `total_payment` dari subtotal + ongkir. Penyimpanan alamat baru, pesanan, transaksi, pengurangan stok, dan bukti pesanan berlangsung dalam satu transaksi database.

Untuk checkout keranjang, kirim `items` dengan maksimal 20 produk berbeda sebagai pengganti `product_id`, `quantity`, dan `expected_unit_price` di tingkat atas. Tiap objek pada `items` berisi ketiga field tersebut. Tetap kirim `request_id` dan satu alamat seperti pada checkout satu produk. Semua harga dan stok diperiksa sebelum perubahan disimpan. Satu bukti gabungan berisi subtotal seluruh produk dan `items` yang mencatat nama, jumlah, subtotal, serta nomor order tiap produk. Satu checkout membuat satu baris pembayaran dengan satu `transaction_code` dan total seluruh item. Konfirmasi pada `/api/admins/transaction/{id}/confirm-payment` berlaku untuk semua order dalam checkout tersebut. Pada checkout lama yang sudah dibayar sebagian, `amount_waiting` menunjukkan sisa nominal untuk dikonfirmasi. Status historis yang bertentangan ditampilkan sebagai `mixed` dan memerlukan peninjauan. Format checkout satu produk dan pengulangan request lama tetap berlaku.

Isi `expected_unit_price` dengan `sale_price` terbaru, termasuk angka 0 untuk produk gratis. Go menghitung ulang diskon dari data produk saat checkout. Perubahan harga jual menghasilkan HTTP 409 agar customer dapat memuat ulang ringkasan sebelum menyetujui nominal baru. Bukti pesanan menyimpan harga yang berlaku saat checkout.

HTTP 401 berarti sesi tidak valid, 403 berarti akun tidak aktif, dan 404 berarti alamat atau pesanan tidak ditemukan untuk customer tersebut. HTTP 409 berarti harga, stok, ketersediaan, atau isi pengulangan permintaan tidak sesuai. HTTP 422 berarti input tidak valid.

Pengujian integrasi dapat dijalankan dengan `python3 scripts/verify_checkout.py --socket /path/to/test/mysql.sock`. Siapkan database sementara bernama `shoplite_checkout_test` yang telah dimigrasi, backend pada port 18194, dan frontend pada port 13194 yang terhubung ke backend tersebut. Skrip membuat data uji dan memeriksa rollback, akses lintas customer, perubahan harga, stok serentak, dan pengulangan permintaan.

Rujukan implementasi tersedia di [router](../internal/adapters/transport/httpapi/router.go), [handler autentikasi](../internal/adapters/transport/httpapi/auth.go), [handler wilayah dan konten](../internal/adapters/transport/httpapi/special.go), [handler katalog](../internal/adapters/transport/httpapi/crud.go), dan [pemetaan respons](../internal/adapters/transport/httpapi/presenter.go).

## Setelah checkout

Terapkan migrasi `0011_checkout_lifecycle.up.sql` sebelum menjalankan API. Checkout baru
mereservasi stok saat dibuat dan memberi waktu 24 jam untuk pembayaran. Pekerja
API memeriksa pesanan kedaluwarsa setiap menit. Konfirmasi pembayaran setelah
batas waktu ditolak meskipun pemeriksaan berikutnya belum berjalan. Pesanan lama
tanpa tenggat tetap bisa dibatalkan jika belum dibayar.

| Method | Endpoint | Akses dan hasil |
|---|---|---|
| POST | `/api/customers/checkout/{request_id}/cancel` | JWT pemilik checkout. Pesanan yang belum dibayar dibatalkan dan stok kembali. |
| POST | `/api/admins/transaction/{id}/fulfillment/cancel` | JWT admin. Kirim `{}` untuk membatalkan checkout yang belum dibayar. |
| POST | `/api/admins/transaction/{id}/fulfillment/ship` | JWT admin. Kirim `tracking_courier` dan `tracking_number` untuk mencatat resi checkout yang sudah lunas. |
| POST | `/api/admins/transaction/{id}/fulfillment/deliver` | JWT admin. Kirim `{}` untuk menandai kiriman diterima. |
| POST | `/api/admins/transaction/{id}/fulfillment/refund` | JWT admin. Catat refund penuh setelah dana dikembalikan melalui kanal pembayaran. Untuk pesanan yang sudah dikirim, set `return_received: true` jika barang fisik telah diterima kembali. |

Pembatalan dan kedaluwarsa mengembalikan stok sekali. Refund sebelum pengiriman
juga mengembalikan stok. Refund setelah pengiriman mengembalikan stok ketika
`return_received` bernilai `true`. Checkout lama yang dibayar sebagian tidak
dapat dibatalkan lewat alur otomatis.

Bukti dan riwayat pesanan menyertakan `payment_due_at`, `can_cancel`, nomor
resi, nama kurir, dan waktu pengiriman, penerimaan, atau pencatatan refund
jika tersedia. Status yang menolak tindakan menghasilkan HTTP 409.
