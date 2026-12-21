package client

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/generated/client"
	"github.com/funtimecoding/soil/pkg/web"
	"github.com/funtimecoding/soil/pkg/web/face"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester"
	"github.com/funtimecoding/soil/pkg/web/stall_client/pool"
)

func build(
	l *locator.Locator,
	a face.Authorizer,
	p *pool.Pool,
) *Client {
	options := []client.ClientOption{client.WithHTTPClient(p.ExchangeClient())}
	r := requester.New(l).WithClient(p.ExchangeClient())

	if a != nil {
		options = append(
			options,
			client.WithRequestEditorFn(web.AuthorizerEditor(a)),
		)
		r.WithAuthorizer(a)
	}

	c, e := client.NewClientWithResponses(l.String(), options...)
	errors.Panic(e)

	return &Client{
		client:     c,
		requester:  r,
		authorizer: a,
		base:       l,
		pool:       p,
	}
}
