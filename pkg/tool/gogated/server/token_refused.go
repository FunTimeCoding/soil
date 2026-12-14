package server

import (
	"authelia.com/provider/oauth2"
	"errors"
)

func tokenRefused(e error) bool {
	var refusal *oauth2.RFC6749Error

	return errors.As(e, &refusal)
}
