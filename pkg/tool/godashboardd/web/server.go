package web

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/service/concern_overview"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/service/link_board"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/types/board_definition"
	"github.com/funtimecoding/soil/pkg/web/view"
)

type Server struct {
	board    *board_definition.Definition
	service  *link_board.Service
	overview *concern_overview.Service
	notifier face.EventNotifier
	reporter face.Reporter
	view     *view.View
}
