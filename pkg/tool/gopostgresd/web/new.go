package web

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/relational/backup_web"
	relational "github.com/funtimecoding/soil/pkg/relational/face"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/constant"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/layout"
	"github.com/funtimecoding/soil/pkg/web/view"
)

func New(
	b relational.BackupService,
	r face.Reporter,
) *Server {
	v := view.New(
		layout.New(constant.Identity, webConstant.ThemeArchive, favicon),
	)

	return &Server{backup: backup_web.New(b, v, r), view: v}
}
