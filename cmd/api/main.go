package main

import (
	"database/sql"
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
	"time"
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

func getEnv(key, fallback string) string {
	env := os.Getenv(key)

	if env == "" {
		return fallback
	}

	return env
}

type statusRecorder struct {
	http.ResponseWriter // embedded: no field name
	status              int
}

func (rec *statusRecorder) WriteHeader(code int) {
	rec.status = code                    // take note
	rec.ResponseWriter.WriteHeader(code) // call the original
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(rec, r)

		slog.Info("request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", rec.status,
			"duration", time.Since(start),
		)

	})
}

func main() {
	port := getEnv("PORT", "8080")
	databasePath := getEnv("DATABASE_PATH", "products.db")
	addr := ":" + port

	db, err := database.Open(databasePath)

	if err != nil {
		slog.Error("open database failed", "error", err)
		os.Exit(1)
	}

	defer db.Close()

	server := &http.Server{
		Addr:         addr,
		Handler:      logRequests(newRouter(db)),
		ReadTimeout:  5 * time.Second,  // reading the request
		WriteTimeout: 10 * time.Second, // writing the response
		IdleTimeout:  60 * time.Second, // idle keep-alive connection
	}

	slog.Info("server running", "addr", addr)

	err = server.ListenAndServe()

	slog.Error("server stopped", "error", err)
	os.Exit(1)
}
