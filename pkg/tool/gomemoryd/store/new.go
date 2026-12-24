package store

import "database/sql"

func New(d *sql.DB) *Store {
	return &Store{database: d}
}
