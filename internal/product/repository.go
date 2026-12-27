package product

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

var ErrProductExists = errors.New("product already exists")
var ErrProductNotFound = errors.New("product not found")

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (repo *Repository) Create(ctx context.Context, product Product) error {
	result, err := repo.db.ExecContext(ctx,
		`INSERT INTO products (name, price, stock) VALUES (?, ?, ?)
	 ON CONFLICT(name) DO NOTHING`,
		product.Name, product.Price, product.Stock,
	)

	if err != nil {
		return fmt.Errorf("create product: %w", err)
	}

	affected, err := result.RowsAffected()

	if err != nil {
		return fmt.Errorf("create product: %w", err)
	}

	if affected == 0 {
		return fmt.Errorf("create product: %w", ErrProductExists)
	}

	return nil

}

func (repo *Repository) List(ctx context.Context) ([]Product, error) {
	rows, err := repo.db.QueryContext(ctx, `SELECT name, price, stock FROM products`)

	if err != nil {
		return nil, fmt.Errorf("list products: %w", err)
	}

	defer rows.Close()

	products := []Product{}

	for rows.Next() {
		var p Product
		err := rows.Scan(&p.Name, &p.Price, &p.Stock)

		if err != nil {
			return nil, fmt.Errorf("list products: %w", err)
		}

		products = append(products, p)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list products: %w", err)
	}

	return products, nil
}

// FindByName returns ErrProductNotFound if there is no match.
func (repo *Repository) FindByName(ctx context.Context, name string) (Product, error) {
	var p Product
	err := repo.db.QueryRowContext(ctx,
		`SELECT name, price, stock FROM products WHERE name = ?`, name,
	).Scan(&p.Name, &p.Price, &p.Stock)

	if errors.Is(err, sql.ErrNoRows) {
		return Product{}, fmt.Errorf("find product by name: %w", ErrProductNotFound)
	}

	if err != nil {
		return Product{}, fmt.Errorf("find product by name: %w", err)
	}

	return p, nil
}
