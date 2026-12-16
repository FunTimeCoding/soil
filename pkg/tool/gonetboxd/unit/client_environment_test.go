package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/strings/join/key_value"
	"github.com/funtimecoding/soil/pkg/tool/gogated/unit/flow_tester"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/client"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/constant"
	"github.com/funtimecoding/soil/pkg/web/authorization/access_token"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"net/http"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestEnvironmentTokenWinsOverGateClient(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithStatus(http.StatusNoContent),
	)
	host, port := upstream_server.HostPort(t, s.URL)
	t.Setenv(constant.HostEnvironment, host)
	t.Setenv(constant.PortEnvironment, strconv.Itoa(port))
	t.Setenv(constant.InsecureEnvironment, "1")
	t.Setenv(constant.TokenEnvironment, "alfa")
	t.Setenv(webConstant.AuthorizationIssuerEnvironment, s.URL)
	t.Setenv(webConstant.AuthorizationClientIdentifierEnvironment, "bravo")
	t.Setenv(webConstant.AuthorizationClientSecretEnvironment, "charlie")
	c := client.NewEnvironment()
	t.Cleanup(c.Close)
	assert.FatalOnError(t, c.Reachable(t.Context()))
	assert.String(
		t,
		"Bearer alfa",
		s.Last().Header.Get(webConstant.AuthorizationHeader),
	)
}

func TestEnvironmentWithoutTokenCallsThroughGate(t *testing.T) {
	gate := flow_tester.New(t)
	m := gate.MachineClient("bravo", "gonetboxd")
	s := upstream_server.New(
		t,
		upstream_server.WithStatus(http.StatusNoContent, http.StatusOK),
		upstream_server.WithObject(),
		upstream_server.WithAnswer("[]"),
	)
	host, port := upstream_server.HostPort(t, s.URL)
	t.Setenv(constant.HostEnvironment, host)
	t.Setenv(constant.PortEnvironment, strconv.Itoa(port))
	t.Setenv(constant.InsecureEnvironment, "1")
	t.Setenv(constant.TokenEnvironment, "")
	assert.FatalOnError(t, os.Unsetenv(constant.TokenEnvironment))
	t.Setenv(webConstant.AuthorizationIssuerEnvironment, gate.Issuer())
	t.Setenv(webConstant.AuthorizationTrustFileEnvironment, gate.TrustPath())
	t.Setenv(
		webConstant.AuthorizationClientIdentifierEnvironment,
		m.ClientIdentifier,
	)
	t.Setenv(webConstant.AuthorizationClientSecretEnvironment, m.ClientSecret)
	t.Setenv(webConstant.ClaudeSessionEnvironment, "Kilo")
	c := client.NewEnvironment()
	t.Cleanup(c.Close)
	assert.FatalOnError(t, c.Reachable(t.Context()))
	token, found := strings.CutPrefix(
		s.Last().Header.Get(webConstant.AuthorizationHeader),
		key_value.Space(webConstant.Bearer, ""),
	)
	assert.True(t, found)
	assert.String(t, "at+jwt", access_token.TokenType(token))
	verified, e := gate.VerifyAccessToken(token, "gonetboxd")
	assert.FatalOnError(t, e)
	assert.String(t, "bravo", verified.Subject)
	_, f := c.ListSites(t.Context())
	assert.FatalOnError(t, f)
	listed, _ := strings.CutPrefix(
		s.Last().Header.Get(webConstant.AuthorizationHeader),
		key_value.Space(webConstant.Bearer, ""),
	)
	assert.String(t, token, listed)
	assert.String(t, "", s.Last().Header.Get(webConstant.ClaudeSessionHeader))
}

func TestEnvironmentTokenNamesSession(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithStatus(http.StatusNoContent, http.StatusOK),
		upstream_server.WithObject(),
		upstream_server.WithAnswer("[]"),
	)
	host, port := upstream_server.HostPort(t, s.URL)
	t.Setenv(constant.HostEnvironment, host)
	t.Setenv(constant.PortEnvironment, strconv.Itoa(port))
	t.Setenv(constant.InsecureEnvironment, "1")
	t.Setenv(constant.TokenEnvironment, "alfa")
	t.Setenv(webConstant.ClaudeSessionEnvironment, "Kilo")
	c := client.NewEnvironment()
	t.Cleanup(c.Close)
	assert.FatalOnError(t, c.Reachable(t.Context()))
	assert.String(
		t,
		"Kilo",
		s.Last().Header.Get(webConstant.ClaudeSessionHeader),
	)
	_, e := c.ListSites(t.Context())
	assert.FatalOnError(t, e)
	assert.String(
		t,
		"Kilo",
		s.Last().Header.Get(webConstant.ClaudeSessionHeader),
	)
}
