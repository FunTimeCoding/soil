package n8n

import (
	"github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester"
)

func New(
	host string,
	token string,
) *Client {
	return &Client{
		requester: requester.New(
			locator.New(host).Base(constant.N8nBase),
		).WithHeader(constant.N8nTokenHeader, token),
	}
}
