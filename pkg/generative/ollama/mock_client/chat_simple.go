package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/ollama/chat_request"
	"github.com/funtimecoding/soil/pkg/generative/ollama/chat_response"
)

func (c *Client) ChatSimple(x context.Context, p string) *chat_response.Response {
	return c.MustChat(x, chat_request.New().User(p))
}
