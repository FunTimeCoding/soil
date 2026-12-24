package header_transport

import "net/http"

func New(
	headers map[string]string,
	r http.RoundTripper,
) *Transport {
	return &Transport{headers: headers, r: r}
}
