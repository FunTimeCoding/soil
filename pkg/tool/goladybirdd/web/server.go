package web

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/service/whitelist"
	"github.com/funtimecoding/soil/pkg/web/view"
)

type Server struct {
	whitelist *whitelist.Service
	notifier  face.EventNotifier
	reporter  face.Reporter
	view      *view.View
}
