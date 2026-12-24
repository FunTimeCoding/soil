package client

import (
	"context"
	"crypto/cipher"
	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/web/authorization/signed_user"
	"github.com/funtimecoding/soil/pkg/web/requester"
	"github.com/funtimecoding/soil/pkg/web/stall_client/pool"
	"sync"
)

type Client struct {
	issuer          string
	identifier      string
	secret          string
	loginPath       string
	callbackLocator string
	scope           string
	secure          bool
	authenticated   func(context.Context, *signed_user.User) error
	seal            cipher.AEAD
	requester       *requester.Requester
	reporter        face.Reporter
	provider        *oidc.Provider
	verifier        *oidc.IDTokenVerifier
	providerMutex   sync.Mutex
	pool            *pool.Pool
}
