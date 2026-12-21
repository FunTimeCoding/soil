package tunnel

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"net"
)

func (t *Tunnel) Start(x context.Context) (int, error) {
	l, e := net.Listen(
		systemConstant.Transmission,
		net.JoinHostPort(webConstant.Loopback, "0"),
	)

	if e != nil {
		return 0, fmt.Errorf("listen: %w", e)
	}

	y := t.scope.Open(x)
	context.AfterFunc(y, func() { errors.LogReclose(l) })
	t.group.Add(1)
	go t.accept(y, l)

	return l.Addr().(*net.TCPAddr).Port, nil
}
