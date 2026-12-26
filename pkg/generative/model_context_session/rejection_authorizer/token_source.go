package rejection_authorizer

import (
	"context"
	"golang.org/x/oauth2"
)

func (a *Authorizer) TokenSource(context.Context) (oauth2.TokenSource, error) {
	return nil, nil
}
