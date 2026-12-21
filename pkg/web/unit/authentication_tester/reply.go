package authentication_tester

import "net/http"

type Reply struct {
	Status   int
	Location string
	Body     string
	Cookies  []*http.Cookie
}
