package client

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/generated/client"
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
	result := &Client{base: l.String(), authorizer: a}
	result.pool = stall_client.New().Traced().Apply(o...).Build()
	generated, e := client.NewClientWithResponses(
		result.base,
		client.WithHTTPClient(result.pool.ExchangeClient()),
		client.WithRequestEditorFn(web.AuthorizerEditor(a)),
	)
	errors.Panic(e)
	result.generated = generated
	result.requester = requester.New(l).
		WithClient(result.pool.ExchangeClient()).
		WithAuthorizer(a)

	return result
}
