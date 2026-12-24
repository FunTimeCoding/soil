package query

import "context"

type DB struct{}

func (d *DB) WithContext(context.Context) *DB {
	return d
}

func (d *DB) Find(any) *DB {
	return d
}

func (d *DB) Count() int {
	return 0
}

func Transact(d *DB, f func(*DB) error) error {
	return f(d)
}
