package mock_client

import (
	"github.com/funtimecoding/soil/pkg/openbao/mock_client"
	"sync"
)

type Client struct {
	mutex   sync.Mutex
	Secrets map[string]map[string]string
	Tamper  string
	Failure error
	Closed  int
	Vault   *mock_client.Client
}
