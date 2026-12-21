package netbox

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/cache"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/stall_client"
)

func New(
	l *locator.Locator,
	token string,
	o ...Option,
) *Client {
	errors.ExitMissing(token, "token")
	result := &Client{
		client: newGenerated(l.String(), token),
		base:   l,
		cache:  cache.New(),
	}

	for _, f := range o {
		f(result)
	}

	b := stall_client.New()

	if result.observer != nil {
		b.Observe(result.observer)
	}

	result.pool = b.Build()
	result.client.GetConfig().HTTPClient = result.pool.ExchangeClient()

	if result.verbose {
		result.client.GetConfig().Debug = true
	}

	return result
}
