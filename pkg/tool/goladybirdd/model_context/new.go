package model_context

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/generative/mark/server"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/service/browser"
)

func New(
	v *browser.Service,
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

	return result
}
