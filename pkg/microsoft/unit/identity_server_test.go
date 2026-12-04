package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/microsoft/constant"
	"github.com/funtimecoding/soil/pkg/microsoft/identity_server"
	"github.com/funtimecoding/soil/pkg/microsoft/unit/identity_tester"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"net/http"
	"strings"
	"testing"
)

func TestIdentityDiscoveryLaysOutTenantEndpoints(t *testing.T) {
	o := identity_tester.New(t)
	d := o.Discovery()
	issuer := o.Server.Issuer()
	tenant := strings.TrimSuffix(issuer, "/v2.0")
	assert.String(t, issuer, d["issuer"].(string))
	assert.String(
		t,
		join.Empty(tenant, "/oauth2/v2.0/authorize"),
		d["authorization_endpoint"].(string),
	)
	assert.String(
		t,
		join.Empty(tenant, "/oauth2/v2.0/token"),
		d["token_endpoint"].(string),
	)
	assert.String(
		t,
		join.Empty(tenant, "/discovery/v2.0/keys"),
		d["jwks_uri"].(string),
	)
	assert.String(
		t,
		join.Empty(tenant, "/oauth2/v2.0/logout"),
		d["end_session_endpoint"].(string),
	)
	_, present := d["code_challenge_methods_supported"]
	assert.False(t, present)
}

func TestIdentitySignInIssuesVerifiableToken(t *testing.T) {
	o := identity_tester.New(t)
	r := o.Server.Register("http://localhost/callback")
	status, reply := o.Redeem(
		r,
		r.Secret,
		o.Code(
			r,
			"openid profile email",
			"nonce-alfa",
			constant.FixtureVerifier,
		),
		constant.FixtureVerifier,
	)
	assert.Integer(t, http.StatusOK, status)
	c := o.Verify(r.Identifier, reply.IdentifierToken)
	assert.String(t, "nonce-alfa", c.Nonce)
	assert.String(t, "Alfa Bravo", c.Name)
	assert.String(t, "alfa.bravo@example.org", c.PreferredUsername)
	assert.True(t, c.Email != nil)
	assert.String(t, "alfa.bravo@example.org", *c.Email)
	assert.String(t, "3d1e9b7a-5c2f-4e8d-9a6b-1f0c7e2d4a58", c.Object)
	assert.String(t, "7f5c2a5e-0a1b-4c3d-8e9f-a0b1c2d3e4f5", c.Tenant)
	assert.String(t, "2.0", c.Version)
	assert.True(t, c.Subject != c.Object)
	assert.String(t, "", reply.RefreshToken)
}

func TestIdentitySubjectDiffersPerClientWhileObjectStays(t *testing.T) {
	o := identity_tester.New(t)
	alfa := o.Server.Register("http://localhost/alfa")
	bravo := o.Server.Register("http://localhost/bravo")
	_, first := o.Redeem(
		alfa,
		alfa.Secret,
		o.Code(alfa, "openid", "", constant.FixtureVerifier),
		constant.FixtureVerifier,
	)
	_, second := o.Redeem(
		bravo,
		bravo.Secret,
		o.Code(bravo, "openid", "", constant.FixtureVerifier),
		constant.FixtureVerifier,
	)
	a := o.Verify(alfa.Identifier, first.IdentifierToken)
	b := o.Verify(bravo.Identifier, second.IdentifierToken)
	assert.True(t, a.Subject != b.Subject)
	assert.String(t, a.Object, b.Object)
}

func TestIdentityLeavesProfileOutWithoutScope(t *testing.T) {
	o := identity_tester.New(t)
	r := o.Server.Register("http://localhost/callback")
	_, reply := o.Redeem(
		r,
		r.Secret,
		o.Code(r, "openid", "", constant.FixtureVerifier),
		constant.FixtureVerifier,
	)
	c := o.Verify(r.Identifier, reply.IdentifierToken)
	assert.String(t, "", c.Name)
	assert.String(t, "", c.PreferredUsername)
	assert.True(t, c.Email == nil)
}

func TestIdentityLeavesEmailOutForUserWithoutOne(t *testing.T) {
	o := identity_tester.New(
		t,
		identity_server.WithUser(
			identity_server.User{
				Object:            "charlie-object",
				Name:              "Charlie Delta",
				PreferredUsername: "charlie.delta@example.org",
			},
		),
	)
	r := o.Server.Register("http://localhost/callback")
	_, reply := o.Redeem(
		r,
		r.Secret,
		o.Code(r, "openid profile email", "", constant.FixtureVerifier),
		constant.FixtureVerifier,
	)
	c := o.Verify(r.Identifier, reply.IdentifierToken)
	assert.String(t, "Charlie Delta", c.Name)
	assert.True(t, c.Email == nil)
}

func TestIdentityHandsRefreshTokenForOfflineAccess(t *testing.T) {
	o := identity_tester.New(t)
	r := o.Server.Register("http://localhost/callback")
	_, reply := o.Redeem(
		r,
		r.Secret,
		o.Code(r, "openid offline_access", "", constant.FixtureVerifier),
		constant.FixtureVerifier,
	)
	assert.True(t, reply.RefreshToken != "")
}

func TestIdentityRefusesWrongVerifier(t *testing.T) {
	o := identity_tester.New(t)
	r := o.Server.Register("http://localhost/callback")
	status, reply := o.Redeem(
		r,
		r.Secret,
		o.Code(r, "openid", "", constant.FixtureVerifier),
		"verifier-bravo-at-least-forty-three-characters-long",
	)
	assert.Integer(t, http.StatusBadRequest, status)
	assert.String(t, "invalid_grant", reply.Error)
	assert.Integers(t, []int{501481}, reply.Codes)
	assert.True(t, strings.HasPrefix(reply.Description, "AADSTS501481: "))
}

func TestIdentityRefusesRedeemedCode(t *testing.T) {
	o := identity_tester.New(t)
	r := o.Server.Register("http://localhost/callback")
	code := o.Code(r, "openid", "", constant.FixtureVerifier)
	o.Redeem(r, r.Secret, code, constant.FixtureVerifier)
	status, reply := o.Redeem(r, r.Secret, code, constant.FixtureVerifier)
	assert.Integer(t, http.StatusBadRequest, status)
	assert.String(t, "invalid_grant", reply.Error)
	assert.Integers(t, []int{54005}, reply.Codes)
}

func TestIdentityRefusesExpiredCode(t *testing.T) {
	o := identity_tester.New(t, identity_server.WithCodeLifetime(0))
	r := o.Server.Register("http://localhost/callback")
	status, reply := o.Redeem(
		r,
		r.Secret,
		o.Code(r, "openid", "", constant.FixtureVerifier),
		constant.FixtureVerifier,
	)
	assert.Integer(t, http.StatusBadRequest, status)
	assert.String(t, "invalid_grant", reply.Error)
	assert.Integers(t, []int{70008}, reply.Codes)
}

func TestIdentityRefusesWrongSecret(t *testing.T) {
	o := identity_tester.New(t)
	r := o.Server.Register("http://localhost/callback")
	status, reply := o.Redeem(
		r,
		"wrong",
		o.Code(r, "openid", "", constant.FixtureVerifier),
		constant.FixtureVerifier,
	)
	assert.Integer(t, http.StatusUnauthorized, status)
	assert.String(t, "invalid_client", reply.Error)
	assert.Integers(t, []int{7000215}, reply.Codes)
}

func TestIdentityRefusesUnregisteredRedirect(t *testing.T) {
	o := identity_tester.New(t)
	r := o.Server.Register("http://localhost/callback")
	status, body := o.Authorize(
		r.Identifier,
		"http://localhost/elsewhere",
		"openid",
		"",
		constant.FixtureVerifier,
	)
	assert.Integer(t, http.StatusBadRequest, status)
	assert.StringContains(t, "AADSTS50011", body)
}

func TestIdentityRefusesUnknownApplication(t *testing.T) {
	status, body := identity_tester.New(t).Authorize(
		"unknown-application",
		"http://localhost/callback",
		"openid",
		"",
		constant.FixtureVerifier,
	)
	assert.Integer(t, http.StatusBadRequest, status)
	assert.StringContains(t, "AADSTS700016", body)
}
