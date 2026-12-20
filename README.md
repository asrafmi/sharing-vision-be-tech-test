# Sharing Vision Backend Technical Test

## Kebutuhan

- Docker dengan Docker Compose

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

## Stop

```bash
docker compose --env-file .env -f docker/docker-compose.yml down
```

Data tetap tersimpan. Tambahkan `-v` untuk menghapusnya juga.
