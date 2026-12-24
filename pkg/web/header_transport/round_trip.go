package header_transport

import "net/http"

func (t *Transport) RoundTrip(e *http.Request) (*http.Response, error) {
	q := e.Clone(e.Context())

	for k, v := range t.headers {
		q.Header.Set(k, v)
	}

	return t.r.RoundTrip(q)
}
