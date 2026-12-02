package reachable_probe

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/refusal"
	"github.com/funtimecoding/soil/pkg/web/requester"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"io"
	"net/http"
)

func Probe(
	x context.Context,
	r *requester.Requester,
) error {
	response, e := r.Exchange(
		request.Get(constant.ReachablePath).WithContext(x),
	)

	if e != nil {
		return e
	}

	defer errors.LogClose(response.Body)

	if response.StatusCode == http.StatusNoContent {
		return nil
	}

	body, f := io.ReadAll(
		io.LimitReader(response.Body, constant.MaximumRefusal),
	)

	if f != nil {
		return fmt.Errorf("read reachable: %w", f)
	}

	return refusal.New("reachable", response, body)
}
