package telemetry

import (
	"github.com/funtimecoding/soil/pkg/telemetry/constant"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/client"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/bearer"
	"github.com/funtimecoding/soil/pkg/web/stall_client"
)

func New(
	host string,
	port int,
	insecure bool,
	o ...stall_client.Option,
) *Client {
	l := locator.New(host).Port(port)

	if insecure {
		l.Insecure()
	}

	return &Client{
		client: client.New(
			l,
			bearer.New(""),
			append(
				[]stall_client.Option{
					stall_client.WithTimeout(constant.RecordTimeout),
				},
				o...,
			)...,
		),
	}
}
