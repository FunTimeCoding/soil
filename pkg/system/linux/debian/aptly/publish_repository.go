package aptly

import (
	"context"
	"github.com/funtimecoding/soil/pkg/system/linux/debian/aptly/request"
	requester "github.com/funtimecoding/soil/pkg/web/requester/request"
	"net/http"
)

func (c *Client) PublishRepository(
	x context.Context,
	repositoryName string,
	distribution string,
	architectures []string,
	passphraseFile string,
) error {
	_, e := c.requester.Bytes(
		x,
		requester.New(http.MethodPost, "/api/publish/:.").WithNotation(
			request.Publish{
				SourceKind:    "local",
				Sources:       []request.PublishSource{{Name: repositoryName}},
				Architectures: architectures,
				Distribution:  distribution,
				Signing:       request.NewSignOption(passphraseFile),
			},
		),
	)

	return e
}
