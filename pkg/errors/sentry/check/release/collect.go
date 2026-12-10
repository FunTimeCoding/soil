package release

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/sentry/basic/response"
	"github.com/funtimecoding/soil/pkg/errors/sentry/check/release/option"
	"github.com/funtimecoding/soil/pkg/errors/sentry/face"
)

func collect(
	c face.SentryClient,
	o *option.Release,
) []response.Release {
	x := context.Background()
	result, e := c.Releases(x, o.Organization, o.Query, o.Limit)
	errors.PanicOnError(e)

	return result
}
