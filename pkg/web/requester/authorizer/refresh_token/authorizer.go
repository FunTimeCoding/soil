package refresh_token

import (
	"github.com/funtimecoding/soil/pkg/web/face"
	"github.com/funtimecoding/soil/pkg/web/stall_client/pool"
	"golang.org/x/oauth2"
	"sync"
)

type Authorizer struct {
	issuer    string
	client    string
	audience  string
	directory string
	store     face.TokenStore
	pool      *pool.Pool
	mutex     sync.Mutex
	locator   string
	token     *oauth2.Token
}
