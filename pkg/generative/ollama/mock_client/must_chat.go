package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/generative/ollama/chat_request"
	"github.com/funtimecoding/soil/pkg/generative/ollama/chat_response"
)

func (c *Client) MustChat(x context.Context, v *chat_request.Request) *chat_response.Response {
	result, e := c.Chat(x, v)
	errors.PanicOnError(e)

	return result
}
