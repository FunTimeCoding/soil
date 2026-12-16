package request

import "net/http"

func (q *Request) Unchanged(status int) bool {
	return !q.ConditionalTime.IsZero() && status == http.StatusNotModified
}
