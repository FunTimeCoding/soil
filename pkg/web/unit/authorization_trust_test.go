package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_configured"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/web/authorization/trust"
	"github.com/funtimecoding/soil/pkg/web/certificate_tester"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/stall_client"
	"github.com/funtimecoding/soil/pkg/web/unit/secure_server"
	"net/http"
	"path/filepath"
	"testing"
)

func TestTrustFileVerifiesItsCertificate(t *testing.T) {
	c := certificate_tester.New(t)
	s := secure_server.New(t, c)
	roots, e := trust.Read(c.Path())
	assert.FatalOnError(t, e)
	p := stall_client.New().Trust(roots).Build()
	t.Cleanup(p.Close)
	r, f := p.Client().Get(s.URL)
	assert.FatalOnError(t, f)
	assert.FatalOnError(t, r.Body.Close())
	assert.Integer(t, http.StatusNoContent, r.StatusCode)
}

func TestTrustFileWithoutCertificateNotConfigured(t *testing.T) {
	path := filepath.Join(t.TempDir(), "empty")
	system.SaveFile(path, "alfa")
	_, e := trust.Read(path)
	assert.True(t, not_configured.Is(e))
}

func TestTrustEnvironmentUnsetLeavesSystemRoots(t *testing.T) {
	t.Setenv(constant.AuthorizationTrustFileEnvironment, "")
	assert.Nil(t, trust.Environment())
}
