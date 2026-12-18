package aptly

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/system/linux/debian/aptly/request"
	requester "github.com/funtimecoding/soil/pkg/web/requester/request"
	"net/http"
)

func (c *Client) UpdatePublish(
	x context.Context,
	distribution string,
	passphraseFile string,
) error {
	_, e := c.requester.Bytes(
		x,
		requester.New(
			http.MethodPut,
			fmt.Sprintf("/api/publish/:./%s", distribution),
		).WithNotation(
			request.UpdatePublish{
				Signing: request.NewSignOption(passphraseFile),
			},
		),
	)

	return e
}
