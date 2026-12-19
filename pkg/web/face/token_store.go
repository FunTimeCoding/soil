package face

import (
	"context"
	"golang.org/x/oauth2"
)

type TokenStore interface {
	FindToken(x context.Context) (*oauth2.Token, bool, error)
	SaveToken(
		x context.Context,
		t *oauth2.Token,
	) error
	DeleteToken(x context.Context) (bool, error)
}
