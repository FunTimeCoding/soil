package pool

import (
	"net/http"
	"time"
)

func New(
	t *http.Transport,
	r http.RoundTripper,
	timeout time.Duration,
) *Pool {
	return &Pool{
		transport: t,
		exchange:  &http.Client{Transport: r, Timeout: timeout},
		manualRedirect: &http.Client{
			Transport: r,
			Timeout:   timeout,
			CheckRedirect: func(
				*http.Request,
				[]*http.Request,
			) error {
				return http.ErrUseLastResponse
			},
		},
		stream: &http.Client{Transport: r},
	}
}
