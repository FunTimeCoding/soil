package openai

import (
	"github.com/funtimecoding/soil/pkg/web/stall_client"
	"github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/option"
)

func New(token string) *Client {
	p := stall_client.New().Build()

	return &Client{
		client: openai.NewClient(
			option.WithAPIKey(token),
			option.WithHTTPClient(p.ExchangeClient()),
		),
		pool: p,
	}
}
