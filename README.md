# LaporKampus Backend

Backend sistem pengaduan dan perbaikan fasilitas kampus berbasis Go (`net/http` Go 1.22+) dan PostgreSQL dengan Clean Architecture murni (tanpa folder/file `controller` maupun `handler`).

## Struktur Direktori
- `cmd/api`: Entrypoint aplikasi dan dependency injection.
- `internal/config`: Konfigurasi environment aplikasi.
- `internal/infrastructure/database`: Koneksi PostgreSQL (`database/sql`).
- `internal/domain`: Entity model, error contract, serta interface repository dan usecase.
- `internal/repository/postgres`: Implementasi query PostgreSQL untuk 4 tabel (`users`, `facilities`, `reports`, `repair_logs`).
- `internal/usecase`: Aturan bisnis dan validasi alur kerja.
- `internal/delivery/http`: HTTP delivery layer, middleware, response helper, dan router `http.ServeMux`.
- `migrations`: Skema SQL PostgreSQL.

## Menjalankan Proyek
1. Salin `.env.example` menjadi `.env` dan sesuaikan kredensial PostgreSQL.
2. Jalankan migrasi `migrations/001_init_schema.sql` ke database PostgreSQL.
3. Jalankan server:
   ```bash
   go run ./cmd/api
   ```
