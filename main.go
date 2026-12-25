package main

import (
	"database/sql"
	"log"
	"net/http"

	_ "github.com/lib/pq"

	"toko-mini/internal/handler"
	"toko-mini/internal/repository"
	"toko-mini/internal/service"
)

func main() {
	dsn := "postgres://postgres:postgres@localhost:5433/toko_mini?sslmode=disable"
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("gagal membuka koneksi database: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("database tidak merespons: %v", err)
	}
	repo := repository.NewStoreRepository(db)
	svc := service.NewStoreService(repo)
	h := handler.NewStoreHandler(svc)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /products", h.GetProducts)
	mux.HandleFunc("POST /orders", h.CreateOrder)
	mux.HandleFunc("GET /orders/{id}", h.GetOrderByID)

	log.Println("Server berjalan di http://localhost:8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatalf("server berhenti: %v", err)
	}
}
