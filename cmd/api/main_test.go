package main

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"users-api/internal/database"
)

func TestEndpoints(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		path       string
		body       string
		wantStatus int
	}{
		{"get existing product", "GET", "/products/Miband", "", http.StatusOK},
		{"get unknown product", "GET", "/products/Vasco", "", http.StatusNotFound},
		{"create product", "POST", "/products", `{"name":"Watch","price":249.9,"stock":7}`, http.StatusCreated},
		{"error creating product", "POST", "/products", `{"price":249.9,"stock":7}`, http.StatusBadRequest},
		{"create duplicated product", "POST", "/products", `{"name":"Miband","price":249.9,"stock":7}`, http.StatusConflict},
		{"create product with invalid json", "POST", "/products", `{"name":"Band","price":249.9,"stock":"5"}`, http.StatusBadRequest},
	}

	db, err := database.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}

	_, err = db.Exec(
		`INSERT INTO products (name, price, stock) VALUES (?, ?, ?)`,
		"Miband", 189.90, 10,
	)
	if err != nil {
		t.Fatal(err)
	}

	defer db.Close()

	router := newRouter(db)

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(test.method, test.path, strings.NewReader(test.body))
			response := httptest.NewRecorder()

			router.ServeHTTP(response, request)

			if response.Code != test.wantStatus {
				t.Errorf("got %d, want %d", response.Code, test.wantStatus)
			}
		})
	}
}
