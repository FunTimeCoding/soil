package telemetry

import (
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/client"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/bearer"
	"time"
)

func New(
	host string,
	port int,
	insecure bool,
) *Client {
	l := locator.New(host).Port(port)

	if insecure {
		l.Insecure()
	}

	return &Client{
		client: client.New(l, bearer.New("")).WithTimeout(5 * time.Second),
	}
}
