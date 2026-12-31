package model_context

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/generative/mark/server"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/service/issue"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/service/usage"
)

func New(
	u *usage.Service,
	i *issue.Service,
	r face.Reporter,
	t face.Recorder,
	l *logger.Logger,
) *Server {
	result := &Server{
		logger:   l,
		server:   server.New(constant.Identity, r).WithRecorder(t).WithLogger(l).Server(),
		usage:    u,
		issue:    i,
		reporter: r,
	}
	result.register()
	result.registerError()

	return result
}
