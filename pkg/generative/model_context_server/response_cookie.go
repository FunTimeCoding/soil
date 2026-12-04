package model_context_server

import (
	"net/http"
	"testing"
)

func responseCookie(
	t *testing.T,
	r *http.Response,
	name string,
) *http.Cookie {
	t.Helper()

	for _, c := range r.Cookies() {
		if c.Name == name {
			return c
		}
	}

	t.Fatalf("%s set no %s cookie", r.Request.URL.Path, name)

	return nil
}
