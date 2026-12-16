package request

import "time"

func (q *Request) WithConditionalTime(t time.Time) *Request {
	q.ConditionalTime = t

	return q
}
