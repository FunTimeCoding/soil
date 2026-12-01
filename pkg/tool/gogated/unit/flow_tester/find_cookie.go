package flow_tester

import "net/http"

func findCookie(
	r *http.Response,
	name string,
) *http.Cookie {
	for _, c := range r.Cookies() {
		if c.Name == name {
			return c
		}
	}

	return nil
}
