package probe

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/network/constant"
	"github.com/funtimecoding/soil/pkg/network/result"
	"net"
)

func (p *Probe) Route(
	x context.Context,
	destination string,
) (*result.Route, error) {
	a, e := p.address(x, destination)

	if e != nil {
		return nil, e
	}

	answer := result.NewRoute(destination)
	answer.Address = a.String()
	c, f := net.Dial(
		constant.DatagramNetwork,
		net.JoinHostPort(a.String(), constant.DiscardPort),
	)

	if f != nil {
		answer.Failure = f.Error()

		return answer, nil
	}

	source := c.LocalAddr().(*net.UDPAddr).IP
	errors.LogClose(c)
	answer.Source = source.String()
	answer.Interface = interfaceName(source)

	if g, okay := gateway(a); okay {
		answer.Gateway = g.String()
	}

	return answer, nil
}
