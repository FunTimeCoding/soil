package band

import (
	"github.com/funtimecoding/soil/pkg/band/constant"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"net/http"
)

func (c *Client) call(
	action string,
	resource string,
	selectors string,
	inner string,
) ([]byte, error) {
	return c.requester.Bytes(
		request.New(http.MethodPost, constant.Path).
			WithBody(
				constant.ContentType,
				[]byte(c.envelope(action, resource, selectors, inner)),
			).
			WithRefusal(refusing(resource)),
	)
}
