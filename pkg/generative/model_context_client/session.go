package model_context_client

import (
	"context"
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/generative/model_context_client/bearer"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"net/http"
)

func Session(
	x context.Context,
	endpoint string,
	base http.RoundTripper,
) (*mcp.ClientSession, error) {
	return mcp.NewClient(
		&mcp.Implementation{
			Name:    soil.TestClient,
			Version: soil.DefaultVersion,
		},
		nil,
	).Connect(
		x,
		&mcp.StreamableClientTransport{
			Endpoint:   endpoint,
			HTTPClient: &http.Client{Transport: bearer.Transport{Base: base}},
		},
		nil,
	)
}
