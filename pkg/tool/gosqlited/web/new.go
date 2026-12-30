package web

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/relational/backup_web"
	relationalConstant "github.com/funtimecoding/soil/pkg/relational/constant"
	relational "github.com/funtimecoding/soil/pkg/relational/face"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/constant"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/layout"
	"github.com/funtimecoding/soil/pkg/web/layout/navigation_item"
	"github.com/funtimecoding/soil/pkg/web/service_icon"
	"github.com/funtimecoding/soil/pkg/web/view"
)

func New(
	b relational.BackupService,
	r face.Reporter,
) *Server {
	v := view.New(
		layout.New(
			constant.Identity,
			webConstant.ThemeArchive,
			service_icon.StructuredQuery,
		).
			WithItems(
				navigation_item.New(
					relationalConstant.BackupsPath,
					relationalConstant.BackupsTitle,
				),
			),
	)

	return &Server{backup: backup_web.New(b, v, r), view: v}
}
