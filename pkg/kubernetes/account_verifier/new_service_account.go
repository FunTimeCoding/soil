package account_verifier

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/kubernetes/client/client"
	"k8s.io/client-go/rest"
)

func NewServiceAccount(
	audience string,
	caller []string,
) *Verifier {
	c, e := rest.InClusterConfig()
	errors.Panic(e)

	return New(client.New(c), audience, caller)
}
