package store

import "database/sql"

func New(
	d *sql.DB,
	model string,
) *Store {
	return &Store{database: d, model: model}
}
