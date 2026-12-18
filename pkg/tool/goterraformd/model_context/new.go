package model_context

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/generative/mark/server"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/goterraformd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goterraformd/service"
)

func New(
	v *service.Service,
	r face.Reporter,
	t face.Recorder,
	l *logger.Logger,
) *Server {
	result := &Server{
		logger:   l,
		server:   server.New(constant.Identity, r).WithRecorder(t).WithLogger(l).Server(),
		service:  v,
		reporter: r,
	}
	result.register()
	result.registerControl()

	return result
}
