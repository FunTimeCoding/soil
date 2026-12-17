package mechanic

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/event/notifier"
	"github.com/funtimecoding/soil/pkg/identity"
	"github.com/funtimecoding/soil/pkg/lifecycle"
	"github.com/funtimecoding/soil/pkg/lifecycle/server"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/option"
)

func Mechanic(
	x context.Context,
	address string,
	extended string,
	serverSide string,
) {
	r := memory.New()
	u := New(notifier.New(), extended, serverSide)
	lifecycle.New(logger.New(x)).WithServer(
		server.New(
			identity.Example(),
			option.New(address, constant.MechanicToken),
			r,
			u.Mount,
		).WithMiddleware(u.Recovery(r)),
	).Serve(x)
}
