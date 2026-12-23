package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"users-api/catalog"
)

var products = []catalog.Product{
	{
		Name:  "Miband",
		Price: 189.90,
		Stock: 5,
	}, {
		Name:  "Amazfit",
		Price: 189.90,
		Stock: 5,
	},
	{
		Name:  "Galaxyfit",
		Price: 189.90,
		Stock: 5,
	},
}

func findProduct(name string) (catalog.Product, error) {
	for _, product := range products {
		if strings.EqualFold(product.Name, name) {
			return product, nil
		}
	}

	return catalog.Product{}, errors.New("product not found")
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	err := json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	if err != nil {
		log.Println(err)
	}
}

func productsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	err := json.NewEncoder(w).Encode(products)
	if err != nil {
		log.Println(err)
	}
}

func getProductHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	name := r.PathValue("name")

	product, err := findProduct(name)

	if err != nil {
		http.Error(w, "product not found", http.StatusNotFound)
		return
	}

	err = json.NewEncoder(w).Encode(product)

	if err != nil {
		log.Println(err)
	}

}

func createProductsHandler(w http.ResponseWriter, r *http.Request) {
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

	_, err = findProduct(product.Name)

	if err == nil {
		http.Error(w, "product already exists", http.StatusConflict)
		return
	}

	products = append(products, product)

	w.WriteHeader(http.StatusCreated)

	err = json.NewEncoder(w).Encode(product)
	if err != nil {
		log.Println(err)
	}

}

func newRouter() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", healthHandler)
	mux.HandleFunc("GET /products", productsHandler)
	mux.HandleFunc("GET /products/{name}", getProductHandler)
	mux.HandleFunc("POST /products", createProductsHandler)
	return mux
}

func main() {
	db, err := openDatabase("products.db")

	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	log.Println("server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", newRouter()))
}
