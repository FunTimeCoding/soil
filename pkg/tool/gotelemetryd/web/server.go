package web

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/service/issue"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/service/usage"
	"github.com/funtimecoding/soil/pkg/web/view"
)

type Server struct {
	usage    *usage.Service
	issue    *issue.Service
	reporter face.Reporter
	view     *view.View
}
