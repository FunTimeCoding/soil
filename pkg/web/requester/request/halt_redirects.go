package request

func (q *Request) HaltRedirects() *Request {
	q.Halting = true

	return q
}
