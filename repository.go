package main

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"users-api/catalog"
)

var ErrProductExists = errors.New("product already exists")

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
		return errors.New("something wrong")
	}

	affected, err := result.RowsAffected()

	if err != nil {
		log.Println(err)
		return errors.New("something wrong")
	}

	if affected == 0 {
		return ErrProductExists
	}

	return nil

}
