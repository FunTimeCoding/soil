package service_tester

import (
	"database/sql"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (o *Tester) Pool() *sql.DB {
	d, e := o.mapper.DB()
	errors.Panic(e)

	return d
}
