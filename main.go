package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"users-api/catalog"
)

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	err := json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	if err != nil {
		log.Println(err)
	}
}

func productsHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		rows, err := db.QueryContext(r.Context(), `SELECT name, price, stock FROM products`)

		if err != nil {
			log.Println(err)
			http.Error(w, "something wrong", http.StatusInternalServerError)
			return
		}

		defer rows.Close()

		products := []catalog.Product{}

		for rows.Next() {
			var product catalog.Product
			err := rows.Scan(&product.Name, &product.Price, &product.Stock)

			if err != nil {
				log.Println(err)
				http.Error(w, "something wrong", http.StatusInternalServerError)
				return
			}

			// check err
			products = append(products, product)
		}

		if err := rows.Err(); err != nil {
			log.Println(err)
			http.Error(w, "something wrong", http.StatusInternalServerError)
			return
		}

		err = json.NewEncoder(w).Encode(products)
		if err != nil {
			log.Println(err)
		}
	}
}

func getProductHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		name := r.PathValue("name")

		var product catalog.Product
		err := db.QueryRowContext(r.Context(),
			`SELECT name, price, stock FROM products WHERE name = ?`, name,
		).Scan(&product.Name, &product.Price, &product.Stock)

		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "product not found", http.StatusNotFound)
			return
		}

		if err != nil {
			log.Println(err)
			http.Error(w, "something wrong", http.StatusInternalServerError)
			return
		}

		err = json.NewEncoder(w).Encode(product)

		if err != nil {
			log.Println(err)
		}
	}

}

func createProductsHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		var product catalog.Product
		err := json.NewDecoder(r.Body).Decode(&product)

		if err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}

		if !product.IsValid() {
			http.Error(w, "invalid product payload", http.StatusBadRequest)
			return
		}

		result, err := db.ExecContext(r.Context(),
			`INSERT INTO products (name, price, stock) VALUES (?, ?, ?)
	 ON CONFLICT(name) DO NOTHING`,
			product.Name, product.Price, product.Stock,
		)

		if err != nil {
			log.Println(err)
			http.Error(w, "something wrong", http.StatusInternalServerError)
			return
		}

		affected, err := result.RowsAffected()

		if err != nil {
			log.Println(err)
			http.Error(w, "something wrong", http.StatusInternalServerError)
			return
		}

		if affected == 0 {
			http.Error(w, "product already exists", http.StatusConflict)
			return
		}

		w.WriteHeader(http.StatusCreated)

		err = json.NewEncoder(w).Encode(product)
		if err != nil {
			log.Println(err)
		}
	}

}

func newRouter(db *sql.DB) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", healthHandler)
	mux.HandleFunc("GET /products", productsHandler(db))
	mux.HandleFunc("GET /products/{name}", getProductHandler(db))
	mux.HandleFunc("POST /products", createProductsHandler(db))
	return mux
}

func main() {
	db, err := openDatabase("products.db")

	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	log.Println("server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", newRouter(db)))
}
