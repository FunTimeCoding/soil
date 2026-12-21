package authentication_tester

import "net/http"

func cookie(
	r *Reply,
	name string,
) *http.Cookie {
	for _, c := range r.Cookies {
		if c.Name == name {
			return c
		}
	}

	return nil
}
