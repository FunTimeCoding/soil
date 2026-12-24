package search_index

import "database/sql"

func New(d *sql.DB) *Index {
	return &Index{database: d}
}
