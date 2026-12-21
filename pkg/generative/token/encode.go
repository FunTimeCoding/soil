package token

import "github.com/funtimecoding/soil/pkg/errors"

func Encode(s string) ([]uint, []string) {
	identifiers, tokens, e := Encoding("gpt-4o").Encode(s, nil, nil)
	errors.Panic(e)

	return identifiers, tokens
}
