package option

import "github.com/funtimecoding/soil/pkg/web/authorization/client"

type Web struct {
	Address       string
	ServiceTokens []string
	Issuer        string
	Authorization func() *client.Client
}
