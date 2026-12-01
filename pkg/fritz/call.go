package fritz

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/fritz/constant"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"net/http"
)

func (c *Client) call(
	path string,
	service string,
	action string,
) ([]byte, error) {
	return c.requester.Bytes(
		request.New(http.MethodPost, path).
			WithBody(
				constant.ContentType,
				[]byte(fmt.Sprintf(constant.EnvelopeFormat, action, service)),
			).
			WithHeader(
				constant.ActionHeader,
				fmt.Sprintf(constant.ActionFormat, service, action),
			).
			WithRefusal(refusing(path, action)),
	)
}
