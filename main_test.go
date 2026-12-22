package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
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

	router := newRouter()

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
