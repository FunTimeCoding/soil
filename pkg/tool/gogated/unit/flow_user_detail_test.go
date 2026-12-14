package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/unit/flow_tester"
	"github.com/funtimecoding/soil/pkg/web/authorization/access_token"
	"net/http"
	"testing"
)

func TestUserDetailAnswersTokenHoldersProfile(t *testing.T) {
	o := flow_tester.New(t)
	r := o.RegisterFleet("https://localhost/callback")
	token := o.ExchangeCode(
		r.ClientIdentifier,
		r.ClientSecret,
		o.AuthorizeAs(
			r.ClientIdentifier,
			"https://localhost/callback",
			"openid profile email",
			constant.FixtureMail,
			constant.FixturePassword,
			constant.SourceLocal,
		),
	)
	status, _, claims := o.UserDetail(token.AccessToken)
	assert.Integer(t, http.StatusOK, status)
	assert.String(
		t,
		o.AdministratorIdentifier(),
		claims[constant.ClaimSubject].(string),
	)
	assert.String(t, "admin@test.internal", claims["name"].(string))
	assert.String(
		t,
		"admin@test.internal",
		claims[constant.ClaimPreferredUsername].(string),
	)
	assert.String(
		t,
		"admin@test.internal",
		claims[constant.ClaimEmail].(string),
	)
}

func TestUserDetailWithoutProfileAnswersSubjectAlone(t *testing.T) {
	o := flow_tester.New(t)
	r := o.RegisterFleet("https://localhost/callback")
	token := o.ExchangeCode(
		r.ClientIdentifier,
		r.ClientSecret,
		o.Authorize(r.ClientIdentifier, "https://localhost/callback"),
	)
	status, _, claims := o.UserDetail(token.AccessToken)
	assert.Integer(t, http.StatusOK, status)
	assert.String(
		t,
		o.AdministratorIdentifier(),
		claims[constant.ClaimSubject].(string),
	)
	assert.Nil(t, claims["name"])
}

func TestUserDetailRefusesDaemonToken(t *testing.T) {
	o := flow_tester.New(t)
	_, token := o.MachineToken(o.MachineClient("alfa", "bravo"), "bravo")
	status, challenge, _ := o.UserDetail(token)
	assert.Integer(t, http.StatusForbidden, status)
	assert.String(t, `Bearer error="insufficient_scope"`, challenge)
}

func TestUserDetailRefusesForgedToken(t *testing.T) {
	status, challenge, _ := flow_tester.New(t).UserDetail("charlie")
	assert.Integer(t, http.StatusUnauthorized, status)
	assert.String(t, `Bearer error="invalid_token"`, challenge)
}

func TestUserDetailAsksForToken(t *testing.T) {
	status, challenge, _ := flow_tester.New(t).UserDetail("")
	assert.Integer(t, http.StatusUnauthorized, status)
	assert.String(t, "Bearer", challenge)
}

func TestVerifierUserDetailNamesTokenHolder(t *testing.T) {
	o := flow_tester.New(t)
	r := o.RegisterFleet("https://localhost/callback")
	token := o.ExchangeCode(
		r.ClientIdentifier,
		r.ClientSecret,
		o.AuthorizeAs(
			r.ClientIdentifier,
			"https://localhost/callback",
			"openid profile email",
			constant.FixtureMail,
			constant.FixturePassword,
			constant.SourceLocal,
		),
	)
	v := access_token.New(o.Issuer(), r.ClientIdentifier).WithTrust(o.Roots())
	t.Cleanup(v.Close)
	u, e := v.UserDetail(t.Context(), token.AccessToken)
	assert.FatalOnError(t, e)
	assert.String(t, o.AdministratorIdentifier(), u.Subject)
	assert.String(t, "admin@test.internal", u.Name)
	assert.String(t, "admin@test.internal", u.Mail)
}

func TestVerifierUserDetailRefusesForgedToken(t *testing.T) {
	o := flow_tester.New(t)
	v := access_token.New(o.Issuer(), "").WithTrust(o.Roots())
	t.Cleanup(v.Close)
	_, e := v.UserDetail(t.Context(), "charlie")
	assert.Error(t, e)
}
