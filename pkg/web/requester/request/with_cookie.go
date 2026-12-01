package request

import "net/http"

func (q *Request) WithCookie(c *http.Cookie) *Request {
	q.Cookies = append(q.Cookies, c)

	return q
}
