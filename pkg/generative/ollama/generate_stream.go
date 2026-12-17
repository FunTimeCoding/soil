package ollama

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/ollama/ollama/api"
)

func (c *Client) GenerateStream(
	x context.Context,
	r *api.GenerateRequest,
	output chan<- string,
	response *api.GenerateResponse,
) error {
	if r.Model == "" {
		r.Model = constant.Llama31
	}

	r.Stream = new(true)
	e := c.client.Generate(
		x,
		r,
		func(r api.GenerateResponse) error {
			if r.Done {
				response.Response = r.Response
				response.Metrics = r.Metrics
				response.Done = r.Done
				response.Model = r.Model
				response.CreatedAt = r.CreatedAt
			}

			select {
			case output <- r.Response:
				return nil
			case <-x.Done():
				return x.Err()
			}
		},
	)
	close(output)

	return e
}
