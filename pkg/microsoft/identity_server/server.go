package identity_server

import (
	"crypto/rsa"
	"net/http/httptest"
	"sync"
	"time"
)

type Server struct {
	User          User
	server        *httptest.Server
	key           *rsa.PrivateKey
	keyIdentifier string
	codeLifetime  time.Duration
	withoutNonce  bool
	authenticated *time.Duration
	refusing      bool
	discoveries   int
	lock          sync.Mutex
	registrations map[string]Registration
	grants        map[string]*grant
}
