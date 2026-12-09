package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gogated/unit/flow_tester"
	"net/http"
	"testing"
)

func TestRefreshNamesOneListedDaemon(t *testing.T) {
	o := flow_tester.New(t)
	c := o.DaemonClient("alfa", "http://localhost/callback", "bravo", "charlie")
	signed := o.ExchangeCode(
		c.ClientIdentifier,
		c.ClientSecret,
		o.Authorize(c.ClientIdentifier, "http://localhost/callback"),
	)
	_, e := o.VerifyAccessToken(signed.AccessToken, "bravo")
	assert.Error(t, e)
	status, bravo := o.RefreshFor(
		c.ClientIdentifier,
		c.ClientSecret,
		signed.RefreshToken,
		"bravo",
	)
	assert.Integer(t, http.StatusOK, status)
	_, f := o.VerifyAccessToken(bravo.AccessToken, "bravo")
	assert.FatalOnError(t, f)
	_, g := o.VerifyAccessToken(bravo.AccessToken, "charlie")
	assert.Error(t, g)
	status, charlie := o.RefreshFor(
		c.ClientIdentifier,
		c.ClientSecret,
		bravo.RefreshToken,
		"charlie",
	)
	assert.Integer(t, http.StatusOK, status)
	_, h := o.VerifyAccessToken(charlie.AccessToken, "charlie")
	assert.FatalOnError(t, h)
}

func TestRefreshRefusesUnlistedDaemon(t *testing.T) {
	o := flow_tester.New(t)
	c := o.DaemonClient("alfa", "http://localhost/callback", "bravo")
	signed := o.ExchangeCode(
		c.ClientIdentifier,
		c.ClientSecret,
		o.Authorize(c.ClientIdentifier, "http://localhost/callback"),
	)
	status, _ := o.RefreshFor(
		c.ClientIdentifier,
		c.ClientSecret,
		signed.RefreshToken,
		"delta",
	)
	assert.Integer(t, http.StatusBadRequest, status)
}
