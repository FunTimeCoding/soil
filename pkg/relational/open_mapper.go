package relational

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/relational/constant"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func openMapper(locator string) *gorm.DB {
	c, e := pgx.ParseConfig(locator)
	errors.Panic(e)
	c.DefaultQueryExecMode = pgx.QueryExecModeExec
	d := stdlib.OpenDB(*c)
	d.SetMaxOpenConns(constant.MaxOpenConnections)
	d.SetMaxIdleConns(constant.MaxIdleConnections)
	m, f := gorm.Open(postgres.New(postgres.Config{Conn: d}), &gorm.Config{})
	errors.Panic(f)

	return m
}
