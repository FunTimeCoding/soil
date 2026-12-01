package iterm

import (
	errorsConstant "github.com/funtimecoding/soil/pkg/errors/constant"
	"github.com/funtimecoding/soil/pkg/iterm/constant"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester"
	"net/http"
)

func New(o ...Option) *Client {
	result := &Client{base: locator.New(constant.DefaultHost).Insecure()}

	for _, f := range o {
		f(result)
	}

	result.requester = requester.New(result.base).
		WithSubject(constant.Subject).
		WithStatus(
			http.StatusUnprocessableEntity,
			errorsConstant.ValidationClass,
		).
		WithBackoff(0)

	return result
}
