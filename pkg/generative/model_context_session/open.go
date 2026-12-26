package model_context_session

import (
	"context"
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/generative/model_context_session/rejection_authorizer"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"net/http"
)

func Open(
	x context.Context,
	name string,
	endpoint string,
	c *http.Client,
) (*mcp.ClientSession, error) {
	return mcp.NewClient(
		&mcp.Implementation{Name: name, Version: soil.DefaultVersion},
		nil,
	).Connect(
		x,
		&mcp.StreamableClientTransport{
			Endpoint:     endpoint,
			HTTPClient:   c,
			OAuthHandler: rejection_authorizer.New(),
		},
		nil,
	)
}
