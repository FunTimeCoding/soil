package loki

import (
	"github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/prometheus/loki/basic"
	"github.com/funtimecoding/soil/pkg/web/locator"
)

func New(
	host string,
	port int,
	secure bool,
	user string,
	password string,
	verbose bool,
) *Client {
	return &Client{
		basic: basic.New(
			locator.NewEndpoint(host, port, secure).Base(constant.LokiBase),
			user,
			password,
			verbose,
		),
	}
}
