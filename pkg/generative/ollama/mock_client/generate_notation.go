package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/ollama/generate_request"
	"github.com/funtimecoding/soil/pkg/generative/ollama/generate_response"
)

func (c *Client) GenerateNotation(x context.Context, p string) *generate_response.Response {
	return c.MustGenerate(x, generate_request.New().Prompt(p).Notation())
}
