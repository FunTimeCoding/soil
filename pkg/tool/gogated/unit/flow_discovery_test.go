package unit

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gogated/unit/flow_tester"
	"testing"
)

func TestDiscoveryNamesServedAddressAsIssuer(t *testing.T) {
	o := flow_tester.New(t)
	d := o.Discovery()
	assert.String(t, fmt.Sprintf("https://localhost:%d", o.Port()), d.Issuer)
}

func TestDiscoveryAdvertisesProfileAndMail(t *testing.T) {
	d := flow_tester.New(t).Discovery()
	assert.Strings(
		t,
		[]string{"openid", "offline_access", "profile", "email"},
		d.ScopesSupported,
	)
	assert.Contains(
		t,
		[]string{"name", "preferred_username", "email", "email_verified"},
		d.ClaimsSupported,
	)
}

func TestDiscoveryIncludesEndpoints(t *testing.T) {
	o := flow_tester.New(t)
	d := o.Discovery()
	assert.StringContains(t, "/authorize", d.AuthorizationEndpoint)
	assert.StringContains(t, "/token", d.TokenEndpoint)
	assert.StringContains(t, "/jwks", d.SigningKeysLocator)
	assert.StringContains(t, "/register", d.RegistrationEndpoint)
	assert.StringContains(t, "/userinfo", d.UserDetailEndpoint)
}

func TestJWKSReturnsKey(t *testing.T) {
	o := flow_tester.New(t)
	keys := o.SigningKeys()
	assert.Integer(t, 1, len(keys.Keys))
	assert.String(t, "RSA", keys.Keys[0].KeyType)
	assert.String(t, "sig", keys.Keys[0].Use)
	assert.String(t, "RS256", keys.Keys[0].Algorithm)
	assert.StringContains(t, "-", keys.Keys[0].KeyIdentifier)
}

func TestAccessTokenNamesPublishedKey(t *testing.T) {
	o := flow_tester.New(t)
	r := o.Register([]string{"https://localhost/callback"})
	tokens := o.ExchangeCode(
		r.ClientIdentifier,
		r.ClientSecret,
		o.Authorize(r.ClientIdentifier, "https://localhost/callback"),
	)
	assert.String(
		t,
		o.SigningKeys().Keys[0].KeyIdentifier,
		o.TokenKeyIdentifier(tokens.AccessToken),
	)
}
