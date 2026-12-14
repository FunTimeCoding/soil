package model_context

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/generative/mark/server"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/service"
)

func New(
	v *service.Service,
	r face.Reporter,
	t face.Recorder,
	l *logger.Logger,
	signOn bool,
) *Server {
	result := &Server{
		logger:   l,
		server:   server.New(constant.Identity, r).WithRecorder(t).WithLogger(l).Server(),
		service:  v,
		reporter: r,
		signOn:   signOn,
	}
	result.register()

	return result
}
