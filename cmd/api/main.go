package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"users-api/internal/database"
	"users-api/internal/product"
)

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	err := json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	if err != nil {
		log.Println(err)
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
		log.Fatal(err)
	}

	defer db.Close()

	log.Println("server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", newRouter(db)))
}
