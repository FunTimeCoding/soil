package model_context

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/generative/mark/server"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/service"
)

func New(
	v *service.Service,
	r face.Reporter,
	t face.Recorder,
	l *logger.Logger,
) *Server {
	result := &Server{
		server: server.New(constant.Identity, r).WithRecorder(t).WithLogger(
			l,
		).Server(),
		service:  v,
		reporter: r,
		logger:   l,
	}
	result.register()

	return result
}
