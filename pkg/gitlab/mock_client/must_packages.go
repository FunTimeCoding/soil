package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"gitlab.com/gitlab-org/api/client-go/v3"
)

func (c *Client) MustPackages(
	x context.Context,
	project int64,
	panicForbidden bool,
) []*gitlab.Package {
	result, e := c.Packages(x, project, panicForbidden)
	errors.Panic(e)

	return result
}
