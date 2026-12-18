package ladybird

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/new_session"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"net/http"
)

func (c *Client) createSession() *new_session.Response {
	result := new_session.NewResponse()
	errors.PanicOnError(
		c.driverRequester().Notation(
			context.Background(),
			request.New(http.MethodPost, constant.LadybirdSessionRoute).
				WithNotation(
					map[string]any{
						"capabilities": map[string]any{
							"alwaysMatch": map[string]any{
								constant.LadybirdWebSocketCapability: true,
							},
						},
					},
				).
				WithClose(),
			result,
		),
	)

	return result
}
