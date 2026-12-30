package service_tester

import (
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/migrate"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/service/link_board"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/store"
)

func (o *Tester) Service() *link_board.Service {
	o.t.Helper()

	if o.service != nil {
		return o.service
	}

	d := relational.Open(logger.New(o.t.Context()), "", o.litePath)
	migrate.AutoMigrate(d)
	o.t.Cleanup(func() { relational.CloseMapper(d) })
	o.service = link_board.New(o.board, store.New(d))

	return o.service
}
