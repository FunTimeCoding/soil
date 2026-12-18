package goupload

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"net/http"
)

func upload(
	x context.Context,
	link string,
	headers map[string]string,
	b []byte,
) error {
	q := request.Absolute(link).
		WithMethod(http.MethodPut).
		WithBody(webConstant.Octets, b)

	for k, v := range headers {
		q.WithHeader(k, v)
	}

	s := requester.New(locator.NewOrigin(link))
	defer s.Close()
	r, e := s.Send(x, q)

	if e != nil {
		return fmt.Errorf("upload failed: %w", e)
	}

	defer errors.LogClose(r.Body)

	if r.StatusCode != http.StatusCreated {
		return fmt.Errorf("upload failed: %d", r.StatusCode)
	}

	return nil
}
