package refresh_token

import (
	"github.com/funtimecoding/soil/pkg/web/face"
	"github.com/funtimecoding/soil/pkg/web/stall_client"
)

func New(
	issuer string,
	client string,
	audience string,
	directory string,
	store face.TokenStore,
) *Authorizer {
	return &Authorizer{
		issuer:    issuer,
		client:    client,
		audience:  audience,
		directory: directory,
		store:     store,
		pool:      stall_client.New().Build(),
	}
}
