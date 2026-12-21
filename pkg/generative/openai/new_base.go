package openai

import (
	"github.com/funtimecoding/soil/pkg/web/stall_client"
	"github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/option"
)

func NewBase(
	base string,
	model string,
) *Client {
	p := stall_client.New().Long().Build()

	return &Client{
		client: openai.NewClient(
			option.WithBaseURL(base),
			option.WithAPIKey(""),
			option.WithHTTPClient(p.ExchangeClient()),
			option.WithMaxRetries(0),
		),
		model: model,
		pool:  p,
	}
}
