package client_credentials

import "github.com/funtimecoding/soil/pkg/web/stall_client"

func New(
	issuer string,
	client string,
	secret string,
	audience string,
) *Authorizer {
	return &Authorizer{
		issuer:   issuer,
		client:   client,
		secret:   secret,
		audience: audience,
		pool:     stall_client.New().Build(),
	}
}
