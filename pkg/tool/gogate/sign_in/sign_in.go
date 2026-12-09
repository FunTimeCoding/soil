package sign_in

import (
	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/funtimecoding/soil/pkg/web/face"
	"github.com/funtimecoding/soil/pkg/web/stall_client/pool"
)

type SignIn struct {
	issuer    string
	client    string
	directory string
	store     face.TokenStore
	open      func(string)
	pool      *pool.Pool
	provider  *oidc.Provider
}
