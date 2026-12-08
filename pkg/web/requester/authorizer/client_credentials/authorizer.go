package client_credentials

import (
	"github.com/funtimecoding/soil/pkg/web/stall_client/pool"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/clientcredentials"
	"sync"
)

type Authorizer struct {
	issuer        string
	client        string
	secret        string
	audience      string
	pool          *pool.Pool
	mutex         sync.Mutex
	configuration *clientcredentials.Config
	source        oauth2.TokenSource
}
