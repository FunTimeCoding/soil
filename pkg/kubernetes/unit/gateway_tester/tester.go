package gateway_tester

import (
	"github.com/funtimecoding/soil/pkg/kubernetes/client"
	"k8s.io/client-go/dynamic"
	"testing"
)

type Tester struct {
	Client  *client.Client
	dynamic dynamic.Interface
	t       *testing.T
}
