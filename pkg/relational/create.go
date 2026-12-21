package relational

import "github.com/funtimecoding/soil/pkg/errors"

func (d *Database) Create(a any) {
	errors.Panic(d.mapper.Create(a).Error)
}
