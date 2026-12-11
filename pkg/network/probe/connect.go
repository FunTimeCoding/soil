package probe

import (
	"context"
	"errors"
	soilErrors "github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/network/constant"
	"github.com/funtimecoding/soil/pkg/network/result"
	"net"
	"os"
	"strconv"
	"syscall"
	"time"
)

func (p *Probe) Connect(
	x context.Context,
	host string,
	port int,
) (*result.Connection, error) {
	if port < 1 || port > 65535 {
		return nil, validation.New(constant.PortInvalid, port)
	}

	answer := result.NewConnection(host, port)
	d := net.Dialer{Timeout: p.timeout}
	start := time.Now()
	c, e := d.DialContext(
		x,
		constant.StreamNetwork,
		net.JoinHostPort(host, strconv.Itoa(port)),
	)
	answer.Milliseconds = milliseconds(time.Since(start))

	switch {
	case e == nil:
		answer.State = constant.StateOpen
		answer.Address = c.RemoteAddr().String()
		soilErrors.LogClose(c)

		return answer, nil
	case errors.Is(e, syscall.ECONNREFUSED):
		answer.State = constant.StateRefused
	case errors.Is(e, os.ErrDeadlineExceeded) ||
		errors.Is(e, context.DeadlineExceeded):
		answer.State = constant.StateTimeout
	default:
		answer.State = constant.StateUnreachable
	}

	answer.Failure = e.Error()

	return answer, nil
}
