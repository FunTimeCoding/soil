package probe

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/network/constant"
	"github.com/funtimecoding/soil/pkg/network/result"
	"golang.org/x/net/icmp"
)

func (p *Probe) Ping(
	x context.Context,
	host string,
	count int,
) (*result.Ping, error) {
	if count < 1 || count > constant.PingCountLimit {
		return nil, validation.New(
			constant.CountInvalid,
			count,
			constant.PingCountLimit,
		)
	}

	answer := result.NewPing(host)
	a, e := p.address(x, host)

	if e != nil {
		answer.Failure = e.Error()

		return answer, nil
	}

	answer.Address = a.String()
	network, _, _, _ := echoKind(a)
	c, e := icmp.ListenPacket(network, "")

	if e != nil {
		answer.Failure = fmt.Errorf(constant.EchoUnpermitted, e).Error()

		return answer, nil
	}

	defer errors.LogClose(c)

	for sequence := 1; sequence <= count; sequence++ {
		answer.Sent++

		if d, okay := p.echo(c, a, sequence); okay {
			answer.Received++
			answer.Milliseconds = append(answer.Milliseconds, milliseconds(d))
		}
	}

	return answer, nil
}
