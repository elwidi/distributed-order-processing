# Distributed Order Processing

REST API sederhana untuk mengelola order menggunakan Go dan PostgreSQL. API menyediakan health check serta proses membuat, membaca, melihat daftar, dan membatalkan order.

## Teknologi

- Go 1.25
- PostgreSQL 17
- `pgx/v5` untuk koneksi database
- `net/http` untuk HTTP server
- Docker Compose untuk lingkungan development

## Menjalankan project

Pastikan Docker dan Docker Compose tersedia. Dari root project, nyalakan PostgreSQL:

```sh
docker compose up -d postgres
```

Terapkan skema database satu kali:

```sh
docker compose exec -T postgres psql -U app -d orders_db < migrations/001_create_orders.sql
```

Kemudian build dan jalankan API:

```sh
docker compose up --build -d api
```

API tersedia di `http://localhost:8085` dan PostgreSQL di `localhost:5433`. Untuk melihat log API atau menghentikan layanan:

```sh
docker compose logs -f api
docker compose down
```

Compose memakai database lokal `orders_db` dengan user `app`; nilai tersebut hanya untuk development dan didefinisikan di `docker-compose.yml`.

## Endpoint

Semua endpoint order mengembalikan data JSON pada respons sukses. Order memiliki `id`, `customer_id`, `status`, `total_amount`, `currency`, `created_at`, dan `updated_at`.

| Method | Path | Fungsi | Sukses |
| --- | --- | --- | ---: |
| `GET` | `/health` | Memeriksa proses API | `200 OK` |
| `GET` | `/ready` | Memeriksa koneksi PostgreSQL | `200 OK` |
| `POST` | `/orders` | Membuat order | `201 Created` |
| `GET` | `/orders` | Mengambil semua order, terbaru lebih dulu | `200 OK` |
| `GET` | `/orders/{id}` | Mengambil satu order berdasarkan UUID | `200 OK` |
| `PATCH` | `/orders/{id}/cancel` | Membatalkan order | `200 OK` |

### Health check

```sh
curl -i http://localhost:8085/health
curl -i http://localhost:8085/ready
```

`/health` melaporkan API hidup. `/ready` melakukan ping ke PostgreSQL; bila database tidak tersedia, responsnya `503 Service Unavailable`.

### Membuat order

Request memerlukan `customer_id` UUID, `total_amount` lebih besar dari nol, serta `currency` tiga karakter. Currency dibersihkan dari spasi di awal/akhir dan diubah menjadi huruf kapital. Status awal dibuat sebagai `CREATED` oleh database.

```sh
curl -i -X POST http://localhost:8085/orders \
  -H 'Content-Type: application/json' \
  -d '{
    "customer_id": "11111111-1111-4111-8111-111111111111",
    "total_amount": 125000,
    "currency": "idr"
  }'
```

### Melihat order

Ganti UUID contoh dengan `id` yang diterima dari proses create.

```sh
curl -i http://localhost:8085/orders
curl -i http://localhost:8085/orders/ORDER_UUID
```

Daftar order diurutkan dari `created_at` terbaru; UUID menjadi pengurut kedua bila waktunya sama. Daftar kosong dikembalikan sebagai array JSON kosong.

### Membatalkan order

`PATCH /orders/{id}/cancel` tidak memerlukan body. Hanya order berstatus `CREATED` yang dapat berubah menjadi `CANCELLED`. Repository menggunakan update bersyarat pada ID dan status, lalu memperbarui `updated_at`. Jika tidak ada baris yang berubah, repository membedakan order yang tidak ditemukan dari order yang statusnya tidak bisa dibatalkan.

```sh
curl -i -X PATCH http://localhost:8085/orders/ORDER_UUID/cancel
```

Request yang sukses mengembalikan objek order dengan status `CANCELLED`. Pemanggilan ulang untuk order yang sudah dibatalkan mengembalikan `409 Conflict`.

## Alur implementasi

`cmd/api/main.go` mendaftarkan route HTTP. Handler memvalidasi input path/body dan memetakan hasil menjadi status HTTP. Service menerapkan validasi data create order dan meneruskan operasi ke repository. Repository menjalankan query PostgreSQL. Skema dan batasan status order ada di `migrations/001_create_orders.sql`; status yang diizinkan saat ini adalah `CREATED` dan `CANCELLED`.

| Kondisi umum | HTTP status |
| --- | ---: |
| JSON create tidak valid atau field create tidak valid | `400 Bad Request` |
| UUID path tidak valid | `400 Bad Request` |
| Order tidak ditemukan pada get/cancel | `404 Not Found` |
| Order tidak dapat dibatalkan dari status saat ini | `409 Conflict` |
| Error internal saat get/list/cancel | `500 Internal Server Error` |

## Test

Perintah verifikasi seluruh package:

```sh
go test ./...
```

Hasil pengecekan pada sesi dokumentasi ini: perintah belum dapat dijalankan karena executable `go` tidak tersedia (`go: command not found`). Repository juga belum memiliki file test Go. Jadi belum ada hasil test pass/fail yang dapat dicatat; jalankan perintah di lingkungan dengan Go 1.25 untuk memverifikasi package.
