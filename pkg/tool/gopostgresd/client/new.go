package client

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/generated/client"
	"github.com/funtimecoding/soil/pkg/web"
	"github.com/funtimecoding/soil/pkg/web/face"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester"
	"github.com/funtimecoding/soil/pkg/web/stall_client"
)

func New(
	l *locator.Locator,
	a face.Authorizer,
	o ...Option,
) *Client {
	result := &Client{base: l, authorizer: a}

	for _, f := range o {
		f(result)
	}

	b := stall_client.New().Traced()

	if result.long {
		b.Long()
	}

	result.pool = b.Build()
	c, e := client.NewClientWithResponses(
		l.String(),
		client.WithHTTPClient(result.pool.Client()),
		client.WithRequestEditorFn(web.AuthorizerEditor(a)),
	)
	errors.PanicOnError(e)
	result.client = c
	result.requester = requester.New(l).
		WithClient(result.pool.Client()).
		WithAuthorizer(a)

	return result
}
