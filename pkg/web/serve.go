package web

import (
	"context"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
)

func Serve(
	c context.Context,
	r http.Handler,
	port int,
	verbose bool,
) {
	s := ServerPort(r, port)
	ServeAsynchronous(s)
	<-c.Done()
	GracefulShutdown(
		context.WithoutCancel(c),
		s,
		constant.ShutdownTimeout,
		verbose,
	)
}
