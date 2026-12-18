package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gogated/unit/flow_tester"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/client_credentials"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClientCredentialsOpensItsDaemonAsService(t *testing.T) {
	o := flow_tester.New(t)
	c := o.MachineClient("alfa", "bravo")
	a := client_credentials.New(
		o.Issuer(),
		c.ClientIdentifier,
		c.ClientSecret,
		"bravo",
	).WithTrust(o.Roots())
	t.Cleanup(a.Close)
	status, shown := o.DaemonActor("bravo", a)
	assert.Integer(t, http.StatusOK, status)
	assert.String(t, "service alfa", shown)
}

func TestDaemonClientSignsUserInAndCallsAsItself(t *testing.T) {
	o := flow_tester.New(t)
	c := o.DaemonClient("alfa", "https://localhost/callback", "bravo")
	token := o.ExchangeCode(
		c.ClientIdentifier,
		c.ClientSecret,
		o.Authorize(c.ClientIdentifier, "https://localhost/callback"),
	)
	verified, e := o.VerifyAccessToken(token.AccessToken, "")
	assert.FatalOnError(t, e)
	assert.String(t, o.AdministratorIdentifier(), verified.Subject)
	assert.String(t, "alfa", o.ClientClaim(verified))
	a := client_credentials.New(
		o.Issuer(),
		c.ClientIdentifier,
		c.ClientSecret,
		"bravo",
	).WithTrust(o.Roots())
	t.Cleanup(a.Close)
	status, shown := o.DaemonActor("bravo", a)
	assert.Integer(t, http.StatusOK, status)
	assert.String(t, "service alfa", shown)
}

func TestClientCredentialsReusesItsToken(t *testing.T) {
	o := flow_tester.New(t)
	c := o.MachineClient("alfa", "bravo")
	a := client_credentials.New(
		o.Issuer(),
		c.ClientIdentifier,
		c.ClientSecret,
		"bravo",
	).WithTrust(o.Roots())
	t.Cleanup(a.Close)
	first := o.Authorization(a)
	assert.String(t, first, o.Authorization(a))
}

func TestClientCredentialsRenewFetchesFreshToken(t *testing.T) {
	o := flow_tester.New(t)
	c := o.MachineClient("alfa", "bravo")
	a := client_credentials.New(
		o.Issuer(),
		c.ClientIdentifier,
		c.ClientSecret,
		"bravo",
	).WithTrust(o.Roots())
	t.Cleanup(a.Close)
	before := o.Authorization(a)
	assert.FatalOnError(t, a.Renew(t.Context()))
	assert.True(t, before != o.Authorization(a))
}

func TestClientCredentialsOutlivesFirstCaller(t *testing.T) {
	o := flow_tester.New(t)
	c := o.MachineClient("alfa", "bravo")
	a := client_credentials.New(
		o.Issuer(),
		c.ClientIdentifier,
		c.ClientSecret,
		"bravo",
	).WithTrust(o.Roots())
	t.Cleanup(a.Close)
	x, cancel := context.WithCancel(t.Context())
	q := httptest.NewRequestWithContext(
		x,
		http.MethodGet,
		webConstant.RootPath,
		nil,
	)
	assert.FatalOnError(t, a.Authorize(q))
	cancel()
	assert.FatalOnError(t, a.Renew(t.Context()))
	assert.True(
		t,
		q.Header.Get(webConstant.AuthorizationHeader) != o.Authorization(a),
	)
}

func TestClientCredentialsWrongSecretRefused(t *testing.T) {
	o := flow_tester.New(t)
	c := o.MachineClient("alfa", "bravo")
	a := client_credentials.New(
		o.Issuer(),
		c.ClientIdentifier,
		"delta",
		"bravo",
	).WithTrust(o.Roots())
	t.Cleanup(a.Close)
	assert.Error(
		t,
		a.Authorize(
			httptest.NewRequest(http.MethodGet, webConstant.RootPath, nil),
		),
	)
}
