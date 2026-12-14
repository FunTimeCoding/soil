package unit

import (
	"encoding/json"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gogated/types/credential"
	"github.com/funtimecoding/soil/pkg/tool/gogated/types/failure"
	"github.com/funtimecoding/soil/pkg/tool/gogated/unit/flow_tester"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/bearer"
	"net/http"
	"testing"
)

func TestPublicClientSignsInOnAnyLoopbackPortAndNamesDaemon(t *testing.T) {
	o := flow_tester.New(t)
	c := o.PublicClient("alfa", "http://127.0.0.1/callback", "bravo")
	signed := o.ExchangeCode(
		c.ClientIdentifier,
		"",
		o.Authorize(c.ClientIdentifier, "http://127.0.0.1:43123/callback"),
	)
	status, bravo := o.RefreshFor(
		c.ClientIdentifier,
		"",
		signed.RefreshToken,
		"bravo",
	)
	assert.Integer(t, http.StatusOK, status)
	_, e := o.VerifyAccessToken(bravo.AccessToken, "bravo")
	assert.FatalOnError(t, e)
}

func TestPublicClientRefreshOpensDaemonAsUser(t *testing.T) {
	o := flow_tester.New(t)
	c := o.PublicClient("alfa", "http://127.0.0.1/callback", "bravo")
	signed := o.ExchangeCode(
		c.ClientIdentifier,
		"",
		o.Authorize(c.ClientIdentifier, "http://127.0.0.1:43123/callback"),
	)
	_, bravo := o.RefreshFor(
		c.ClientIdentifier,
		"",
		signed.RefreshToken,
		"bravo",
	)
	status, shown := o.DaemonActor("bravo", bearer.New(bravo.AccessToken))
	assert.Integer(t, http.StatusOK, status)
	assert.String(t, join.Space("user", o.AdministratorIdentifier()), shown)
	status, _ = o.DaemonActor("bravo", bearer.New(signed.AccessToken))
	assert.Integer(t, http.StatusUnauthorized, status)
}

func TestPublicClientRegisteredWithoutSecret(t *testing.T) {
	o := flow_tester.New(t)
	c := o.PublicClient("alfa", "http://127.0.0.1/callback", "bravo")
	assert.String(t, "", c.ClientSecret)
	answer, e := json.Marshal(
		credential.New(c.ClientIdentifier, c.ClientSecret),
	)
	assert.FatalOnError(t, e)
	assert.String(t, `{"identifier":"alfa"}`, string(answer))
}

func TestPublicClientGetsNoTokenOfItsOwn(t *testing.T) {
	o := flow_tester.New(t)
	c := o.PublicClient("alfa", "http://127.0.0.1/callback", "bravo")
	status, _ := o.MachineToken(c, "bravo")
	assert.Integer(t, http.StatusBadRequest, status)
}

func TestConfidentialClientPlainRedirectRefused(t *testing.T) {
	o := flow_tester.New(t)
	c := o.DaemonClient("alfa", "http://localhost/callback", "bravo")
	response := o.ResumeAuthorize(
		c.ClientIdentifier,
		"http://localhost/callback",
		nil,
		nil,
	)
	defer errors.PanicClose(response.Body)
	var refusal failure.Failure
	assert.FatalOnError(t, json.NewDecoder(response.Body).Decode(&refusal))
	assert.Integer(t, http.StatusBadRequest, response.StatusCode)
	assert.String(t, "invalid_request", refusal.Error)
}
