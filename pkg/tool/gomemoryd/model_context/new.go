package model_context

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/generative/mark/server"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/service"
)

func New(
	s *service.Service,
	r face.Reporter,
	t face.Recorder,
	l *logger.Logger,
) *Server {
	result := &Server{
		logger:   l,
		server:   server.New(constant.Identity, r).WithRecorder(t).WithLogger(l).Server(),
		service:  s,
		reporter: r,
	}
	result.register()
	result.registerResources()

	return result
}
