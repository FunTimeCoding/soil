package token_check

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/basic"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"io"
)

func rawGet(
	x context.Context,
	target string,
	user string,
	token string,
) {
	r := requester.New(locator.NewOrigin(target)).
		WithAuthorizer(basic.New(user, token))
	defer r.Close()
	response, e := r.Exchange(x, request.Absolute(target))
	errors.PanicOnError(e)
	defer errors.PanicClose(response.Body)
	body, f := io.ReadAll(response.Body)
	errors.PanicOnError(f)
	console.Format("  Status: %d\n", response.StatusCode)
	console.Format("  Body (first 500): %.500s\n", body)
}
