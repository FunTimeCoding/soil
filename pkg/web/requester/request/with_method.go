package request

func (q *Request) WithMethod(method string) *Request {
	q.Method = method

	return q
}
