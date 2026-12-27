package product

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

type failingStore struct{}

var errBoom = errors.New("database is down")

func (s failingStore) List(ctx context.Context) ([]Product, error) {
	return nil, errBoom
}

func (s failingStore) FindByName(ctx context.Context, name string) (Product, error) {
	return Product{}, errBoom
}

func (s failingStore) Create(ctx context.Context, p Product) error {
	return errBoom
}

func TestListReturns500WhenStoreFails(t *testing.T) {
	h := NewHandler(failingStore{}) // no database at all

	req := httptest.NewRequest(http.MethodGet, "/products", nil)
	rec := httptest.NewRecorder()

	h.List(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("got %d, want %d", rec.Code, http.StatusInternalServerError)
	}
}

func TestGetReturns500WhenStoreFails(t *testing.T) {
	h := NewHandler(failingStore{}) // no database at all

	req := httptest.NewRequest(http.MethodGet, "/products/:name", nil)
	rec := httptest.NewRecorder()

	h.Get(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("got %d, want %d", rec.Code, http.StatusInternalServerError)
	}
}
