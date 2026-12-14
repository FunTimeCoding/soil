package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gogated/unit/flow_tester"
	"github.com/funtimecoding/soil/pkg/web/authorization/access_token"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/bearer"
	"net/http"
	"testing"
)

func TestMachineTokenNamesClientAndDaemon(t *testing.T) {
	o := flow_tester.New(t)
	c := o.MachineClient("alfa", "bravo")
	status, token := o.MachineToken(c, "bravo")
	assert.Integer(t, http.StatusOK, status)
	verified, e := o.VerifyAccessToken(token, "bravo")
	assert.FatalOnError(t, e)
	assert.String(t, "alfa", verified.Subject)
	assert.String(t, "alfa", o.ClientClaim(verified))
	assert.Strings(t, []string{"bravo"}, verified.Audience)
	assert.String(t, "at+jwt", access_token.TokenType(token))
}

func TestUserAccessTokenNamesUserAndClient(t *testing.T) {
	o := flow_tester.New(t)
	r := o.RegisterFleet("https://localhost/callback")
	token := o.ExchangeCode(
		r.ClientIdentifier,
		r.ClientSecret,
		o.Authorize(r.ClientIdentifier, "https://localhost/callback"),
	)
	verified, e := o.VerifyAccessToken(token.AccessToken, "")
	assert.FatalOnError(t, e)
	assert.String(t, o.AdministratorIdentifier(), verified.Subject)
	assert.String(t, r.ClientIdentifier, o.ClientClaim(verified))
	assert.String(t, "at+jwt", access_token.TokenType(token.AccessToken))
}

func TestMachineTokenOpensItsDaemonAsService(t *testing.T) {
	o := flow_tester.New(t)
	c := o.MachineClient("alfa", "bravo")
	_, token := o.MachineToken(c, "bravo")
	status, shown := o.DaemonActor("bravo", bearer.New(token))
	assert.Integer(t, http.StatusOK, status)
	assert.String(t, "service alfa", shown)
}

func TestMachineTokenOpensOnlyItsDaemon(t *testing.T) {
	o := flow_tester.New(t)
	c := o.MachineClient("alfa", "bravo", "charlie")
	_, token := o.MachineToken(c, "bravo")
	status, _ := o.DaemonActor("charlie", bearer.New(token))
	assert.Integer(t, http.StatusUnauthorized, status)
}

func TestIdentityTokenRefusedAsAccess(t *testing.T) {
	o := flow_tester.New(t)
	r := o.RegisterFleet("https://localhost/callback")
	token := o.ExchangeCode(
		r.ClientIdentifier,
		r.ClientSecret,
		o.Authorize(r.ClientIdentifier, "https://localhost/callback"),
	)
	status, _ := o.DaemonActor(
		r.ClientIdentifier,
		bearer.New(token.IdentityToken),
	)
	assert.Integer(t, http.StatusUnauthorized, status)
}

func TestMachineTokenRefusedForUnlistedDaemon(t *testing.T) {
	o := flow_tester.New(t)
	c := o.MachineClient("alfa", "bravo")
	status, _ := o.MachineToken(c, "charlie")
	assert.Integer(t, http.StatusBadRequest, status)
}

func TestMachineTokenNeedsDaemon(t *testing.T) {
	o := flow_tester.New(t)
	c := o.MachineClient("alfa", "bravo")
	status, _ := o.MachineToken(c, "")
	assert.Integer(t, http.StatusBadRequest, status)
}

func TestClientAssertionRefused(t *testing.T) {
	o := flow_tester.New(t)
	c := o.MachineClient("alfa", "bravo")
	status, refusal := o.AssertionToken(c.ClientIdentifier, true, "bravo")
	assert.Integer(t, http.StatusUnauthorized, status)
	assert.String(t, "invalid_client", refusal)
}

func TestClientAssertionWithoutIdentifierRefused(t *testing.T) {
	o := flow_tester.New(t)
	c := o.MachineClient("alfa", "bravo")
	status, refusal := o.AssertionToken(c.ClientIdentifier, false, "bravo")
	assert.Integer(t, http.StatusUnauthorized, status)
	assert.String(t, "invalid_client", refusal)
}
