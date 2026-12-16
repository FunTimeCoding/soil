package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/inventory"
	"github.com/funtimecoding/soil/pkg/provision/client"
	"github.com/funtimecoding/soil/pkg/provision/types/downstream_instance"
	"github.com/funtimecoding/soil/pkg/strings/join/key_value"
	"github.com/funtimecoding/soil/pkg/tool/gogated/unit/flow_tester"
	"github.com/funtimecoding/soil/pkg/web/authorization/access_token"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDownstreamInventoryLoadsInstances(t *testing.T) {
	path := filepath.Join(t.TempDir(), "downstream.yaml")
	assert.FatalOnError(
		t,
		os.WriteFile(
			path,
			[]byte(
				"instances:\n- name: alfa\n  host: bravo.test\n  port: 8080\n  insecure: true\n  token: charlie\n- name: delta\n  host: echo.test\n",
			),
			0o600,
		),
	)
	v := inventory.Load[downstream_instance.Instance](path)
	assert.Count(t, 2, v.Instances)
	assert.String(
		t,
		"http://bravo.test:8080",
		v.Instances[0].Locator().String(),
	)
	assert.String(t, "https://echo.test", v.Instances[1].Locator().String())
}

func TestDownstreamInstanceRefusesMissingHost(t *testing.T) {
	assert.Error(t, downstream_instance.New("alfa", "").Validate())
}

func TestDownstreamTokenSendsBearer(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithStatus(http.StatusNoContent),
	)
	host, port := upstream_server.HostPort(t, s.URL)
	i := downstream_instance.New("goansibled", host)
	i.Port = port
	i.Insecure = true
	i.Token = "alfa"
	c := client.New(i.Locator(), i.Authorizer())
	t.Cleanup(c.Close)
	assert.FatalOnError(t, c.Reachable(t.Context()))
	assert.String(
		t,
		"Bearer alfa",
		s.Last().Header.Get(webConstant.AuthorizationHeader),
	)
}

func TestDownstreamWithoutTokenCallsThroughGate(t *testing.T) {
	gate := flow_tester.New(t)
	m := gate.MachineClient("bravo", "goansibled")
	s := upstream_server.New(
		t,
		upstream_server.WithStatus(http.StatusNoContent),
	)
	host, port := upstream_server.HostPort(t, s.URL)
	t.Setenv(webConstant.AuthorizationIssuerEnvironment, gate.Issuer())
	t.Setenv(webConstant.AuthorizationTrustFileEnvironment, gate.TrustPath())
	t.Setenv(
		webConstant.AuthorizationClientIdentifierEnvironment,
		m.ClientIdentifier,
	)
	t.Setenv(webConstant.AuthorizationClientSecretEnvironment, m.ClientSecret)
	i := downstream_instance.New("goansibled", host)
	i.Port = port
	i.Insecure = true
	c := client.New(i.Locator(), i.Authorizer())
	t.Cleanup(c.Close)
	assert.FatalOnError(t, c.Reachable(t.Context()))
	token, found := strings.CutPrefix(
		s.Last().Header.Get(webConstant.AuthorizationHeader),
		key_value.Space(webConstant.Bearer, ""),
	)
	assert.True(t, found)
	assert.String(t, "at+jwt", access_token.TokenType(token))
	verified, e := gate.VerifyAccessToken(token, "goansibled")
	assert.FatalOnError(t, e)
	assert.String(t, "bravo", verified.Subject)
}
