package client

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/goraidparsed/generated/client"
	"github.com/funtimecoding/soil/pkg/web"
	"github.com/funtimecoding/soil/pkg/web/face"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester"
	"github.com/funtimecoding/soil/pkg/web/stall_client"
)

func New(
	l *locator.Locator,
	a face.Authorizer,
	o ...stall_client.Option,
) *Client {
	p := stall_client.New().Traced().Apply(o...).Build()
	c, e := client.NewClientWithResponses(
		l.String(),
		client.WithHTTPClient(p.ExchangeClient()),
		client.WithRequestEditorFn(web.AuthorizerEditor(a)),
	)
	errors.Panic(e)

	return &Client{
		client: c,
		requester: requester.New(l).WithClient(p.ExchangeClient()).WithAuthorizer(
			a,
		),
		authorizer: a,
		base:       l,
		pool:       p,
	}
}
