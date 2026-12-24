package postgres

import "github.com/jackc/pgx/v5/pgxpool"

func New(locator string) (*Client, error) {
	c, e := pgxpool.ParseConfig(locator)

	if e != nil {
		return nil, e
	}

	return &Client{configuration: c}, nil
}
