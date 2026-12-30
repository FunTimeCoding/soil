package stray

import "example/fakegorm"

func Begin(d *fakegorm.DB) *fakegorm.DB {
	return d.Begin()
}
