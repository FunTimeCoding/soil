package web

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/service"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/types/board_definition"
	"github.com/funtimecoding/soil/pkg/web/view"
)

type Server struct {
	board    *board_definition.Definition
	service  *service.Service
	notifier face.EventNotifier
	reporter face.Reporter
	view     *view.View
}
