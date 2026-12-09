package sign_in

import (
	"github.com/funtimecoding/soil/pkg/web/face"
	"github.com/funtimecoding/soil/pkg/web/stall_client"
)

func New(
	issuer string,
	client string,
	directory string,
	store face.TokenStore,
	open func(string),
) *SignIn {
	return &SignIn{
		issuer:    issuer,
		client:    client,
		directory: directory,
		store:     store,
		open:      open,
		pool:      stall_client.New().Build(),
	}
}
