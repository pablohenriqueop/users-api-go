package main

import (
	"database/sql"
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
	"users-api/internal/database"
	"users-api/internal/product"
)

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	err := json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	if err != nil {
		slog.Error("error on encoding health handler", "error", err)
	}
}

func newRouter(db *sql.DB) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", healthHandler)

	// products
	h := product.NewHandler(product.NewRepository(db))
	mux.HandleFunc("GET /products", h.List)
	mux.HandleFunc("GET /products/{name}", h.Get)
	mux.HandleFunc("POST /products", h.Create)
	return mux
}

func main() {
	db, err := database.Open("products.db")

	if err != nil {
		slog.Error("open database failed", "error", err)
		os.Exit(1)
	}

	defer db.Close()

	slog.Info("server running", "addr", ":8080")

	err = http.ListenAndServe(":8080", newRouter(db))
	slog.Error("server stopped", "error", err)
	os.Exit(1)
}
