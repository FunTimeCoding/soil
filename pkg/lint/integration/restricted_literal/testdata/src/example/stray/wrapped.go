package stray

import "example/fakehttp"

type Wrapped fakehttp.Body

type Lookalike struct {
	Error string
}

func Answered() (Wrapped, Lookalike) {
	return Wrapped{Error: "wrapped"}, Lookalike{Error: "lookalike"}
}
