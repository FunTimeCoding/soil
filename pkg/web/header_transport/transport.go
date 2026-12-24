package header_transport

import "net/http"

type Transport struct {
	headers map[string]string
	r       http.RoundTripper
}
