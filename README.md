# Article API

Build ID: kd7

REST API berbasis Go, Gin, dan PostgreSQL untuk mengelola artikel dan author.
API menyediakan pembuatan dan pembaruan artikel, pencarian teks, filter author,
serta pagination.

## Teknologi

- Go (versi sesuai `go.mod`)
- Gin untuk HTTP routing dan JSON
- PostgreSQL sebagai database
- `database/sql` dengan driver `lib/pq`
- PostgreSQL Full-Text Search dengan kolom `tsvector` dan indeks GIN

## Prasyarat

1. Go terpasang.
2. PostgreSQL terpasang dan berjalan.
3. PostgreSQL client tools (`psql`) tersedia untuk menjalankan migrasi.

## Konfigurasi dan menjalankan

Buat database kosong, misalnya `article_api`, lalu siapkan file `.env` di root
project:

```env
DATABASE_URL=postgres://postgres:password@localhost:5432/article_api?sslmode=disable
PORT=8080
```

Ganti username, password, host, port, dan nama database sesuai konfigurasi
PostgreSQL Anda. `sslmode=disable` hanya contoh untuk PostgreSQL lokal yang tidak
mengaktifkan SSL. Jangan commit `.env` atau membagikan kredensial database.

Jalankan migrasi berurutan dari root project:

```powershell
psql "$env:DATABASE_URL" -v ON_ERROR_STOP=1 -f .\migrations\000001_create_authors_table.up.sql
psql "$env:DATABASE_URL" -v ON_ERROR_STOP=1 -f .\migrations\000002_create_articles_table.up.sql
```

Catatan: `psql` tidak otomatis membaca `.env`. Sebelum menjalankan migrasi,
set `DATABASE_URL` pada PowerShell:

```powershell
$env:DATABASE_URL = "postgres://postgres:password@localhost:5432/article_api?sslmode=disable"
```

Jalankan service:

```powershell
go run .\cmd\api
```

Server menggunakan port dari `PORT`, atau `8080` jika variabel tersebut tidak
disetel.

**Catatan startup:** route `GET /api/authors/{id}` berkonflik dengan
`GET /api/authors/name/{name}` pada wildcard Gin; hal serupa terjadi pada route
artikel berdasarkan ID dan judul. Gin tidak mengizinkan bentuk route tersebut
bersamaan dan dapat panic ketika server mendaftarkan route. Pindahkan lookup
berdasarkan ID ke path eksplisit seperti `/api/authors/id/{id}` dan
`/api/articles/id/{id}`, atau ubah salah satu lookup menjadi query parameter,
sebelum menjalankan server.

## Endpoint

Semua endpoint aplikasi berada di bawah prefix `/api`.

| Method | Path | Keterangan |
| --- | --- | --- |
| `POST` | `/api/authors` | Membuat author |
| `GET` | `/api/authors` | Daftar author; mendukung `name`, `page`, `limit` |
| `GET` | `/api/authors/name/{name}` | Mencari author berdasarkan nama |
| `GET` | `/api/authors/{id}` | Mengambil author berdasarkan ID |
| `POST` | `/api/articles` | Membuat artikel |
| `GET` | `/api/articles` | Daftar artikel, pencarian, filter, dan pagination |
| `GET` | `/api/articles/title/{title}` | Mencari artikel berdasarkan judul |
| `PUT` | `/api/articles/{id}` | Memperbarui artikel |

### Membuat author

```http
POST /api/authors
Content-Type: application/json

{
  "name": "Contoh Penulis"
}
```

Nama author wajib diisi dan minimal 2 karakter. ID author dibuat oleh server.

### Membuat artikel

```http
POST /api/articles
Content-Type: application/json

{
  "title": "Energi terbarukan",
  "body": "Artikel tentang renewable energy dan energi terbarukan.",
  "author_id": "UUID_AUTHOR"
}
```

`title` minimal 2 karakter, `body` minimal 10 karakter, dan `author_id` harus
merujuk ke author yang sudah ada.

### Mencari dan memfilter artikel

```http
GET /api/articles?query=energi%20terbarukan&author=Contoh%20Penulis&page=1&limit=20
```

- `query`: pencarian full-text pada judul dan isi artikel. Query diproses dengan
  konfigurasi PostgreSQL `simple`, sehingga tidak memerlukan bahasa yang dicatat
  per artikel dan dapat digunakan untuk teks campuran Indonesia/Inggris.
- `author`: pencocokan nama author tanpa membedakan kapitalisasi. Karena nama
  author tidak unik, hasil dapat mencakup artikel dari beberapa author dengan
  nama sama.
- `page`: nomor halaman, mulai dari 1; default `1`.
- `limit`: jumlah maksimum hasil, antara 1 dan 100; default `100`.

Hasil diurutkan berdasarkan `created_at` terbaru. Respons menyertakan daftar di
`data` dan metadata pagination di `meta`, termasuk `total_items`.

### Daftar dan pencarian author

```http
GET /api/authors?name=contoh&page=1&limit=20
GET /api/authors/name/Contoh%20Penulis
GET /api/authors/UUID_AUTHOR
```

Parameter `name` pada daftar author merupakan pencarian sebagian tanpa
membedakan kapitalisasi. Endpoint `/api/authors/name/{name}` mencari nama secara
persis. Karena nama dapat dimiliki beberapa author, gunakan endpoint berdasarkan
ID untuk memilih author yang tidak ambigu.

### Mencari judul dan memperbarui artikel

```http
GET /api/articles/title/Energi%20terbarukan
```

```http
PUT /api/articles/UUID_ARTICLE
Content-Type: application/json

{
  "title": "Energi terbarukan di Indonesia",
  "body": "Artikel yang diperbarui tentang renewable energy.",
  "author_id": "UUID_AUTHOR"
}
```

Payload update mengikuti validasi pembuatan artikel. Respons error menggunakan
JSON dengan properti `error`; input tidak valid menghasilkan HTTP `400` dan
resource yang tidak ditemukan menghasilkan HTTP `404`.

## Model data dan pencarian

Tabel `authors` menyimpan ID dan nama author. Tabel `articles` menyimpan ID,
relasi `author_id`, judul, isi, dan waktu pembuatan. `search_vector` adalah
generated column PostgreSQL yang menggabungkan judul dan isi menggunakan
`to_tsvector('simple', ...)`; GIN index digunakan untuk pencarian full-text.

Indeks tambahan mendukung filter author dan pengurutan waktu pembuatan.
Migrasi berada di direktori `migrations`. File migrasi `.down.sql` menghapus
tabel dan data; gunakan dengan hati-hati dan jangan jalankan pada database
produksi tanpa backup.

## Benchmark

Fixture satu juta artikel dan instruksi untuk mengambil query plan ada di
[`benchmark/README.md`](benchmark/README.md). Gunakan database disposable untuk
menjalankan seed dan benchmark. File `benchmark/plans-raw.txt` berisi output plan
yang tersimpan di repository; hasil dan performa aktual bergantung pada mesin
dan versi PostgreSQL yang menjalankan benchmark.

## Batasan yang perlu diketahui

- Assessment mensyaratkan nama module `articlesvc-kd7` dan tabel utama
  `articles_kd7`. Checkout yang didokumentasikan ini masih memakai nama module
  `github.com/yuudantaa/golang-news-api` dan tabel `articles`; sesuaikan
  `go.mod`, import Go, migrasi, dan query repository sebelum submission jika
  syarat tersebut masih berlaku.
- Pagination menggunakan `LIMIT/OFFSET`; halaman yang sangat dalam dapat menjadi
  lebih lambat dibandingkan keyset pagination.
- Endpoint daftar juga menghitung total hasil, yang dapat mahal pada dataset
  besar.
- Belum ada idempotency key untuk mencegah duplikasi saat request `POST` dicoba
  ulang oleh client.
- Sebelum dipakai untuk beban produksi, ukur query plan dan kapasitas database
  menggunakan dataset serta lingkungan deployment yang dituju.

