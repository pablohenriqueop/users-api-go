package main

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"users-api/catalog"
)

var ErrProductExists = errors.New("product already exists")
var ErrProductNotFound = errors.New("product not found")

type ProductRepository struct {
	db *sql.DB
}

func NewProductRepository(db *sql.DB) *ProductRepository {
	return &ProductRepository{db: db}
}

func (repo *ProductRepository) Create(ctx context.Context, product catalog.Product) error {
	result, err := repo.db.ExecContext(ctx,
		`INSERT INTO products (name, price, stock) VALUES (?, ?, ?)
	 ON CONFLICT(name) DO NOTHING`,
		product.Name, product.Price, product.Stock,
	)

	if err != nil {
		log.Println(err)
		return err
	}

	affected, err := result.RowsAffected()

	if err != nil {
		log.Println(err)
		return err
	}

	if affected == 0 {
		return ErrProductExists
	}

	return nil

}

func (repo *ProductRepository) List(ctx context.Context) ([]catalog.Product, error) {
	rows, err := repo.db.QueryContext(ctx, `SELECT name, price, stock FROM products`)

	if err != nil {
		log.Println(err)
		// http.Error(w, "", http.StatusInternalServerError)
		return nil, err
	}

	defer rows.Close()

	products := []catalog.Product{}

	for rows.Next() {
		var product catalog.Product
		err := rows.Scan(&product.Name, &product.Price, &product.Stock)

		if err != nil {
			log.Println(err)
			// http.Error(w, "something wrong", http.StatusInternalServerError)
			return nil, err
		}

		// check err
		products = append(products, product)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return products, nil
}

// FindByName returns ErrProductNotFound if there is no match.
func (repo *ProductRepository) FindByName(ctx context.Context, name string) (catalog.Product, error) {
	var product catalog.Product
	err := repo.db.QueryRowContext(ctx,
		`SELECT name, price, stock FROM products WHERE name = ?`, name,
	).Scan(&product.Name, &product.Price, &product.Stock)

	if errors.Is(err, sql.ErrNoRows) {
		return catalog.Product{}, ErrProductNotFound
	}

	if err != nil {
		return catalog.Product{}, err
	}

	return product, nil
}
