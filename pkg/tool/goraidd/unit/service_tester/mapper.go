package service_tester

import (
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/relational"
	"gorm.io/gorm"
)

func (o *Tester) Mapper() *gorm.DB {
	o.t.Helper()
	o.Service()
	m := relational.Open(logger.New(o.t.Context()), "", o.litePath)
	o.t.Cleanup(func() { relational.CloseMapper(m) })

	return m
}
