package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/ollama/generate_request"
	"github.com/funtimecoding/soil/pkg/generative/ollama/generate_response"
	"github.com/ollama/ollama/api"
)

func (c *Client) Generate(
	x context.Context,
	v *generate_request.Request,
) (*generate_response.Response, error) {
	if e := x.Err(); e != nil {
		return nil, e
	}

	text := c.answer(v.Get().Prompt)

	if c.Failure != nil {
		return nil, c.Failure
	}

	return generate_response.New(&api.GenerateResponse{Response: text}), nil
}
