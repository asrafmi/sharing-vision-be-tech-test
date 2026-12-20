# Sharing Vision Backend Technical Test

## Kebutuhan

- Docker dengan Docker Compose
- Go 1.25 atau lebih baru

## Setup env

Salin file contoh, lalu sesuaikan isinya kalau perlu:

```bash
cp .env.example .env
```

## Soal 1: Membuat database dan tabel `posts` secara manual

SQL-nya ada di [database/posts.sql](database/posts.sql).
Semua perintah dijalankan dari root project.

1. Start MySQL dan phpMyAdmin:

   ```bash
   docker compose --env-file .env -f docker/docker-compose.yml up -d --wait
   ```

   Kalau gagal saat pertama kali karena MySQL belum siap, jalankan lagi perintah yang sama.

2. Jalankan SQL:

   ```bash
   docker compose --env-file .env -f docker/docker-compose.yml exec -T db sh -c 'mysql -uroot -p"$MYSQL_ROOT_PASSWORD"' < database/posts.sql
   ```

3. Cek hasilnya:

   ```bash
   docker compose --env-file .env -f docker/docker-compose.yml exec db sh -c 'mysql -uroot -p"$MYSQL_ROOT_PASSWORD" -e "DESCRIBE article.posts"'
   ```

   Bisa juga lewat phpMyAdmin di http://localhost:8080 (atau sesuai `PHPMYADMIN_PORT`)
   dengan user `root` dan password `DB_PASSWORD`, lalu buka database `article` dan tabel `posts`.

## Soal 2: Membuat database `article` lewat migrate

Cara ini membuat database dan tabel yang sama dengan soal 1, jadi cukup pakai salah satu aja.
File migration ada di [database/migrations](database/migrations).

1. Pastikan MySQL sudah jalan (langkah 1 di soal 1).

2. Load `.env` ke terminal, karena aplikasi Go tidak membacanya otomatis:

   ```bash
   set -a; source .env; set +a
   ```

3. Jalankan migration dari root project:

   ```bash
   go run ./cmd/migrate
   ```

4. Cek hasilnya:

   ```bash
   docker compose --env-file .env -f docker/docker-compose.yml exec db sh -c 'mysql -uroot -p"$MYSQL_ROOT_PASSWORD" -e "SHOW TABLES FROM article"'
   ```

   Harus muncul `posts` dan `schema_migrations` (pencatat versi migration).

Untuk menghapus tabel `posts` beserta isinya:

```bash
go run ./cmd/migrate down
```

## Soal 3 dan 4: API article dan validasi

Setelah database siap (soal 1 atau 2), jalankan dari root project:

```bash
set -a; source .env; set +a
go run ./cmd/api
```

API jalan di http://localhost:8000 (atau sesuai `APP_PORT`).

| Method | URL                         | Keterangan         | Sukses     |
|--------|-----------------------------|--------------------|------------|
| POST   | `/article/`                 | Membuat article    | 201 `{}`   |
| GET    | `/article/{limit}/{offset}` | List dengan paging | 200 array  |
| GET    | `/article/{id}`             | Detail article     | 200 object |
| PUT    | `/article/{id}`             | Mengubah article   | 200 `{}`   |
| DELETE | `/article/{id}`             | Menghapus permanen | 200 `{}`   |

Body untuk POST dan PUT, semua field wajib:

| Field      | Aturan                              |
|------------|-------------------------------------|
| `title`    | 20 sampai 200 karakter              |
| `content`  | minimal 200 karakter                |
| `category` | 3 sampai 100 karakter               |
| `status`   | `publish`, `draft`, atau `thrash`   |

Input tidak valid dibalas 400, article tidak ditemukan 404.

## Soal 5: Postman Collection

Import [docs/api/article.postman_collection.json](docs/api/article.postman_collection.json),
lalu jalankan request berurutan. Request list menyimpan id article terakhir di halaman itu
ke variable `article_id`, yang dipakai request detail, update, dan delete.

## Stop

```bash
docker compose --env-file .env -f docker/docker-compose.yml down
```

Data tetap tersimpan. Tambahkan `-v` untuk menghapusnya juga.
