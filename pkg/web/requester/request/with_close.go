package request

func (q *Request) WithClose() *Request {
	q.Close = true

	return q
}
