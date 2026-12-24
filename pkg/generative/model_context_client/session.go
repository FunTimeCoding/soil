package model_context_client

import (
	"context"
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/generative/model_context_session"
	"github.com/funtimecoding/soil/pkg/strings/join/key_value"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/header_transport"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"net/http"
)

func Session(
	x context.Context,
	endpoint string,
	base http.RoundTripper,
) (*mcp.ClientSession, error) {
	return model_context_session.Open(
		x,
		soil.TestClient,
		endpoint,
		&http.Client{
			Transport: header_transport.New(
				map[string]string{
					webConstant.AuthorizationHeader: key_value.Space(
						webConstant.Bearer,
						constant.ModelContextTestToken,
					),
				},
				base,
			),
		},
	)
}
