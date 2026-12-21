package login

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
) *Client {
	return &Client{
		issuer:    issuer,
		client:    client,
		directory: directory,
		store:     store,
		open:      open,
		pool:      stall_client.New().Build(),
	}
}
