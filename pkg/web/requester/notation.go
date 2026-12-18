package requester

import (
	"context"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
)

func (r *Requester) Notation(
	x context.Context,
	q *request.Request,
	out any,
) error {
	_, e := r.NotationHeader(x, q, out)

	return e
}
