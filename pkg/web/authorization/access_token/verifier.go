package access_token

import (
	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/funtimecoding/soil/pkg/web/stall_client/pool"
	"sync"
)

type Verifier struct {
	issuer   string
	audience string
	pool     *pool.Pool
	mutex    sync.Mutex
	provider *oidc.Provider
	verifier *oidc.IDTokenVerifier
}
