package requester

import (
	"context"
	"encoding/json"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"net/http"
)

func (r *Requester) NotationHeader(
	x context.Context,
	q *request.Request,
	out any,
) (http.Header, error) {
	response, e := r.Send(x, q)

	if e != nil {
		return nil, e
	}

	defer errors.LogClose(response.Body)

	if f := json.NewDecoder(response.Body).Decode(out); f != nil {
		return nil, unexpected.Format(
			"%s%s: answer is not JSON: %s",
			response.Request.URL.Host,
			response.Request.URL.Path,
			f,
		)
	}

	return response.Header, nil
}
