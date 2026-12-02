package requester

import "github.com/funtimecoding/soil/pkg/web/requester/request"

func (r *Requester) Notation(
	q *request.Request,
	out any,
) error {
	_, e := r.NotationHeader(q, out)

	return e
}
