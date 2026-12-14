package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/directory/mock_client"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/gogated/unit/flow_tester"
	"net/http"
	"testing"
)

func TestTokenCarriesLocalAccountProfileAndMail(t *testing.T) {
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
	c := o.IdentityClaims(r.ClientIdentifier, token.IdentityToken)
	assert.String(t, o.AdministratorIdentifier(), c.Subject)
	assert.String(t, "admin@test.internal", c.Name)
	assert.String(t, "admin@test.internal", c.PreferredUsername)
	assert.String(t, "admin@test.internal", *c.Email)
	assert.False(t, *c.EmailVerified)
}

func TestTokenCarriesDirectoryMailAsVerified(t *testing.T) {
	d := mock_client.New("")
	d.AddEntry("unique-1", "member", "member@example.test", "secret", true)
	o := flow_tester.New(t, base.WithDirectory(d))
	r := o.RegisterFleet("https://localhost/callback")
	token := o.ExchangeCode(
		r.ClientIdentifier,
		r.ClientSecret,
		o.AuthorizeAs(
			r.ClientIdentifier,
			"https://localhost/callback",
			"openid profile email",
			"member",
			"secret",
			constant.SourceDirectory,
		),
	)
	c := o.IdentityClaims(r.ClientIdentifier, token.IdentityToken)
	assert.String(t, "member", c.PreferredUsername)
	assert.String(t, "member@example.test", *c.Email)
	assert.True(t, *c.EmailVerified)
}

func TestSingleSignOnStopsWhenDirectoryDropsMember(t *testing.T) {
	d := mock_client.New("")
	d.AddEntry("unique-1", "member", "member@example.test", "secret", true)
	o := flow_tester.New(t, base.WithDirectory(d))
	r := o.RegisterFleet("https://localhost/callback")
	first := o.AuthorizeAs(
		r.ClientIdentifier,
		"https://localhost/callback",
		constant.ScopeOpenIdentity,
		"member",
		"secret",
		constant.SourceDirectory,
	)
	d.SetMember("member", false)
	response := o.ResumeAuthorize(
		r.ClientIdentifier,
		"https://localhost/callback",
		first.AuthenticationCookie,
		nil,
	)
	errors.PanicClose(response.Body)
	assert.Integer(t, http.StatusOK, response.StatusCode)
	assert.String(t, "", response.Header.Get("Location"))
}

func TestSeededAdminClientAllowsProfileAndMail(t *testing.T) {
	assert.String(
		t,
		"openid offline profile email",
		flow_tester.New(t).AdminClientScopes(),
	)
}

func TestTokenLeavesProfileOutWithoutScope(t *testing.T) {
	o := flow_tester.New(t)
	r := o.RegisterFleet("https://localhost/callback")
	token := o.ExchangeCode(
		r.ClientIdentifier,
		r.ClientSecret,
		o.AuthorizeAs(
			r.ClientIdentifier,
			"https://localhost/callback",
			constant.ScopeOpenIdentity,
			constant.FixtureMail,
			constant.FixturePassword,
			constant.SourceLocal,
		),
	)
	c := o.IdentityClaims(r.ClientIdentifier, token.IdentityToken)
	assert.String(t, "", c.Name)
	assert.Nil(t, c.Email)
}

func TestSingleSignOnTokenCarriesProfile(t *testing.T) {
	o := flow_tester.New(t)
	r := o.RegisterFleet("https://localhost/callback")
	first := o.AuthorizeAs(
		r.ClientIdentifier,
		"https://localhost/callback",
		constant.ScopeOpenIdentity,
		constant.FixtureMail,
		constant.FixturePassword,
		constant.SourceLocal,
	)
	token := o.ExchangeCode(
		r.ClientIdentifier,
		r.ClientSecret,
		o.ResumeAs(
			r.ClientIdentifier,
			"https://localhost/callback",
			first.AuthenticationCookie,
			"openid profile",
			nil,
		),
	)
	c := o.IdentityClaims(r.ClientIdentifier, token.IdentityToken)
	assert.String(t, "admin@test.internal", c.Name)
}
