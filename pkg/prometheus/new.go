package prometheus

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/prometheus/client"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/stall_client"
	"github.com/prometheus/client_golang/api/prometheus/v1"
)

func New(
	host string,
	port int,
	secure bool,
	user string,
	password string,
	o ...Option,
) *Client {
	errors.ExitMissing(host, "host")
	b := stall_client.New()

	if user != "" || password != "" {
		b.BasicAuth(user, password)
	}

	p := b.Build()
	connection := locator.NewEndpoint(host, port, secure)
	raw := client.New(connection.String(), p.ExchangeClient().Transport)
	result := &Client{
		client: v1.NewAPI(raw),
		raw:    raw,
		pool:   p,
		link:   connection.Copy(),
	}

	for _, f := range o {
		f(result)
	}

	return result
}
