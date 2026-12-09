package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/unit/flow_tester"
	"testing"
)

func TestRefreshNamesSignedInUser(t *testing.T) {
	o := flow_tester.New(t)
	c := o.PublicClient("alfa", "http://127.0.0.1/callback", "bravo")
	signed := o.ExchangeCode(
		c.ClientIdentifier,
		"",
		o.AuthorizeAs(
			c.ClientIdentifier,
			"http://127.0.0.1:43123/callback",
			"openid offline profile email",
			constant.FixtureMail,
			constant.FixturePassword,
			constant.SourceLocal,
		),
	)
	refreshed := o.RefreshToken(c.ClientIdentifier, "", signed.RefreshToken)
	claims := o.IdentityClaims(c.ClientIdentifier, refreshed.IdentityToken)
	assert.String(t, o.AdministratorIdentifier(), claims.Subject)
	assert.String(t, "admin@test.internal", claims.Name)
}
