package main

import (
	"database/sql"

	_ "modernc.org/sqlite"
)

func openDatabase(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}

	// sql.Open does not connect yet, Ping does
	if err := db.Ping(); err != nil {
		return nil, err
	}

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS products (
			id    INTEGER PRIMARY KEY AUTOINCREMENT,
			name  TEXT    NOT NULL UNIQUE COLLATE NOCASE,
			price REAL    NOT NULL,
			stock INTEGER NOT NULL
		)
	`)
	if err != nil {
		return nil, err
	}

	return db, nil
}
