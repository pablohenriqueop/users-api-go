package product

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
)

type Store interface {
	List(ctx context.Context) ([]Product, error)
	FindByName(ctx context.Context, name string) (Product, error)
	Create(ctx context.Context, p Product) error
}

type Handler struct {
	repo Store
}

func NewHandler(repo Store) *Handler {
	return &Handler{repo: repo}
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	products, err := h.repo.List(r.Context())

	if err != nil {
		slog.Error("list products failed", "error", err)
		http.Error(w, "list products failed", http.StatusInternalServerError)
		return
	}

	err = json.NewEncoder(w).Encode(products)
	if err != nil {
		slog.Error("list products failed", "error", err)
	}
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	name := r.PathValue("name")

	p, err := h.repo.FindByName(r.Context(), name)

	if errors.Is(err, ErrProductNotFound) {
		http.Error(w, "product not found", http.StatusNotFound)
		return
	}

	if err != nil {
		slog.Error("get product failed", "name", name, "error", err)
		http.Error(w, "get product failed", http.StatusInternalServerError)
		return
	}

	err = json.NewEncoder(w).Encode(p)

	if err != nil {
		slog.Error("get product failed", "name", name, "error", err)
	}
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var p Product
	err := json.NewDecoder(r.Body).Decode(&p)

	if err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	if !p.IsValid() {
		http.Error(w, "invalid product payload", http.StatusBadRequest)
		return
	}

	err = h.repo.Create(r.Context(), p)

	if errors.Is(err, ErrProductExists) {
		http.Error(w, "product already exists", http.StatusConflict)
		return
	}

	if err != nil {
		slog.Error("create product failed", "error", err)
		http.Error(w, "create product failed", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)

	err = json.NewEncoder(w).Encode(p)
	if err != nil {
		slog.Error("create product failed", "error", err)
	}
}
