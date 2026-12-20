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

## Stop

```bash
docker compose --env-file .env -f docker/docker-compose.yml down
```

Data tetap tersimpan. Tambahkan `-v` untuk menghapusnya juga.
