package session_header

import "net/http"

type Transport struct {
	Base     http.RoundTripper
	Callsign string
}
