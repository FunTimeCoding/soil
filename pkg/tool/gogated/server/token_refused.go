package server

import (
	"errors"
	"github.com/ory/fosite"
)

func tokenRefused(e error) bool {
	var refusal *fosite.RFC6749Error

	return errors.As(e, &refusal)
}
