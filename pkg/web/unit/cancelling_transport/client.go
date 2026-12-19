package cancelling_transport

import "net/http"

func (t *Transport) Client() *http.Client {
	return &http.Client{Transport: t} // goanalyze:ignore restricted_literal
}
