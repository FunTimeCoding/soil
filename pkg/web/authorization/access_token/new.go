package access_token

import "github.com/funtimecoding/soil/pkg/web/stall_client"

func New(
	issuer string,
	audience string,
) *Verifier {
	return &Verifier{
		issuer:   issuer,
		audience: audience,
		pool:     stall_client.New().Build(),
	}
}
