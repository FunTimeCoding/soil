package identity_server

import (
	"crypto/rand"
	"crypto/rsa"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/microsoft/constant"
	"github.com/google/uuid"
	"net/http"
	"net/http/httptest"
	"testing"
)

func New(
	t *testing.T,
	o ...Option,
) *Server {
	t.Helper()
	key, e := rsa.GenerateKey(rand.Reader, 2048)
	assert.FatalOnError(t, e)
	result := &Server{
		User: User{
			Object:            constant.FixtureObject,
			Name:              constant.FixtureName,
			PreferredUsername: constant.FixturePreferredUsername,
			Mail:              constant.FixturePreferredUsername,
		},
		key:           key,
		keyIdentifier: uuid.New().String(),
		codeLifetime:  constant.CodeLifetime,
		registrations: map[string]Registration{},
		grants:        map[string]*grant{},
	}

	for _, f := range o {
		f(result)
	}

	result.server = httptest.NewServer(http.HandlerFunc(result.serve))
	t.Cleanup(result.server.Close)

	return result
}
