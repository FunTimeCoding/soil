package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/cache"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/header"
	"github.com/funtimecoding/soil/pkg/web/stall_client"
	"github.com/netbox-community/go-netbox/v4"
)

func New(
	l *locator.Locator,
	token string,
	o ...Option,
) *Client {
	errors.FatalOnEmpty(token, "token")
	result := &Client{
		context: context.Background(),
		client:  netbox.NewAPIClientFor(l.String(), token),
		base:    l,
		cache:   cache.New(),
	}

	for _, f := range o {
		f(result)
	}

	b := stall_client.New()

	if result.observer != nil {
		b.Observe(result.observer)
	}

	result.pool = b.Build()
	result.client.GetConfig().HTTPClient = result.pool.Client()
	configuration := result.client.GetConfig()
	result.requester = requester.New(
		locator.NewOrigin(configuration.Servers[0].URL),
	).
		WithClient(result.pool.Client()).
		WithRefusal(refusal.Response)

	for k, v := range configuration.DefaultHeader {
		if k == webConstant.Authorization {
			result.requester.WithAuthorizer(header.New(k, v))

			continue
		}

		result.requester.WithHeader(k, v)
	}

	if result.verbose {
		result.client.GetConfig().Debug = true
	}

	return result
}
