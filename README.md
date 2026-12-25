# Toko Mini REST API (Go + PostgreSQL)
**Nama:** Muhammad Yusuf Qardhawi  
**NRP:** 5053241026  
**Mata Kuliah / Kelas:** Pengembangan Backend Dasar M  
**Video Demo YouTube:** [Video Youtube](https://www.youtube.com/watch?v=xrung05C7ik) / [https://youtu.be/flfrE1wKvRs](https://www.youtube.com/watch?v=xrung05C7ik)
---
## Deskripsi Proyek
REST API sederhana untuk studi kasus **Toko Mini** menggunakan bahasa **Go** dan database **PostgreSQL** dengan pemisahan layer `handler`, `service`, dan `repository`.
### Tabel Database
1. `products` (`id`, `name`, `price`, `stock`, `created_at`) — dilengkapi constraint `CHECK (stock >= 0)`.
2. `orders` (`id`, `product_id`, `quantity`, `total_price`, `created_at`) — terhubung ke `products(id)`.
### Aturan Bisnis & Concurrency
- Setiap pesanan baru (`POST /orders`) mengurangi stok produk secara otomatis.
- Pesanan yang melebihi stok yang tersedia ditolak dengan status **`409 Conflict`**.
- Untuk mencegah *race condition* ketika dua permintaan datang bersamaan, proses pemesanan dijalankan di dalam transaksi database (`BeginTx` / `Commit` / `Rollback`) dengan penguncian baris **`SELECT ... FOR UPDATE`**.
---
## Cara Menjalankan
1. **Jalankan PostgreSQL menggunakan Docker Compose:**
   ```powershell
   docker compose up -d
   ```
   Database `toko_mini` akan berjalan pada port `5433` dan otomatis menjalankan `init.sql`.
2. **Install dependency Go:**
   ```powershell
   go mod tidy
   ```
3. **Jalankan server API:**
   ```powershell
   go run main.go
   ```
   Server berjalan di `http://localhost:8080`.
---
## Pengujian (`curl.exe` di PowerShell)
1. **Lihat daftar produk (`200 OK`):**
   ```powershell
   curl.exe -i http://localhost:8080/products
   ```
2. **Buat pesanan berhasil (`201 Created`):**
   ```powershell
   curl.exe --% -i -X POST http://localhost:8080/orders -H "Content-Type: application/json" -d "{\"product_id\": 1, \"quantity\": 2}"
   ```
3. **Data tidak ditemukan (`404 Not Found`):**
   ```powershell
   curl.exe -i http://localhost:8080/orders/999
   ```
4. **Pelanggaran aturan / stok tidak cukup (`409 Conflict`):**
   ```powershell
   curl.exe --% -i -X POST http://localhost:8080/orders -H "Content-Type: application/json" -d "{\"product_id\": 3, \"quantity\": 5}"
   ```
5. **Cek isi database PostgreSQL:**
   ```powershell
   docker exec -it toko-mini-db psql -U postgres -d toko_mini -c "SELECT id, name, price, stock FROM products ORDER BY id;"
   docker exec -it toko-mini-db psql -U postgres -d toko_mini -c "SELECT id, product_id, quantity, total_price FROM orders ORDER BY id;"
   ```
