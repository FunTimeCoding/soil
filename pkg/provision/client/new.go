package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/provision/generated/client"
	"github.com/funtimecoding/soil/pkg/web"
	"github.com/funtimecoding/soil/pkg/web/face"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester"
	"github.com/funtimecoding/soil/pkg/web/stall_client"
)

func New(
	l *locator.Locator,
	a face.Authorizer,
) *Client {
	p := stall_client.New().Traced().Build()
	c, e := client.NewClientWithResponses(
		l.String(),
		client.WithHTTPClient(p.Client()),
		client.WithRequestEditorFn(web.AuthorizerEditor(a)),
	)
	errors.PanicOnError(e)

	return &Client{
		context:    context.Background(),
		client:     c,
		requester:  requester.New(l).WithClient(p.Client()).WithAuthorizer(a),
		authorizer: a,
		pool:       p,
		base:       l,
	}
}
