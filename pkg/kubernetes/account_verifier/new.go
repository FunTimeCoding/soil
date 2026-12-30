package account_verifier

import "k8s.io/client-go/kubernetes"

func New(
	c kubernetes.Interface,
	audience string,
	caller []string,
) *Verifier {
	return &Verifier{client: c, audience: audience, caller: caller}
}
