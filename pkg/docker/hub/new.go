package hub

import (
	"github.com/funtimecoding/soil/pkg/docker/constant"
	errorsConstant "github.com/funtimecoding/soil/pkg/errors/constant"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester"
	"net/http"
)

func New(o ...Option) *Client {
	result := &Client{}

	for _, p := range o {
		p(result)
	}

	if result.base == nil {
		result.base = locator.New(constant.Host).Base(constant.BasePath)
	}

	result.requester = requester.New(result.base).
		WithHeader(webConstant.AcceptHeader, webConstant.Object).
		WithSubject("docker hub").
		WithStatus(http.StatusForbidden, errorsConstant.ForbiddenClass)

	return result
}
