package request

func (q *Request) StopAtRedirect() *Request {
	q.Halting = true

	return q
}
