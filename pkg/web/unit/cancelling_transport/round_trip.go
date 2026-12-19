package cancelling_transport

import (
	"io"
	"net/http"
	"strings"
)

func (t *Transport) RoundTrip(q *http.Request) (*http.Response, error) {
	t.mutex.Lock()
	t.trips++
	t.mutex.Unlock()
	t.cancel()

	return &http.Response{
		StatusCode: t.status,
		Status:     http.StatusText(t.status),
		Header:     http.Header{},
		Body:       io.NopCloser(strings.NewReader("")),
		Request:    q,
	}, nil // goanalyze:ignore restricted_literal
}
