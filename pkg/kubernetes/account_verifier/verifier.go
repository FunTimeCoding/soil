package account_verifier

import "k8s.io/client-go/kubernetes"

type Verifier struct {
	client   kubernetes.Interface
	audience string
	caller   []string
}
