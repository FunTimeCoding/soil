package model_context

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/generative/mark/server"
	"github.com/funtimecoding/soil/pkg/generative/model_context/selection"
	"github.com/funtimecoding/soil/pkg/inventory/instance_tool"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/service/backup"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/service/catalog"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/service/query"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/types/sqlite_instance"
)

func New(
	c *catalog.Service,
	q *query.Service,
	b *backup.Service,
	i *sqlite_instance.Inventory,
	n *selection.Selection,
	r face.Reporter,
	t face.Recorder,
	l *logger.Logger,
) *Server {
	result := &Server{
		logger: l,
		server: server.New(constant.Identity, r).WithInstructions(
			instance_tool.Instructions(constant.Identity, len(i.Instances)),
		).WithRecorder(t).WithSessionEnd(n.Clear).WithLogger(l).Server(),
		catalog:   c,
		sql:       q,
		backup:    b,
		instances: instance_tool.New(i, n, r),
		reporter:  r,
	}
	result.register()

	return result
}
