package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/user"
	"testing"
)

func TestDirectoryUserClaimsNameAccountAndVerifiedMail(t *testing.T) {
	c := user.NewDirectory(
		"alfa-identifier",
		"alfa-unique",
		"alfa",
		"alfa@example.test",
		"Alfa Bravo",
	).IdentityClaims(
		[]string{
			constant.ScopeOpenIdentity,
			constant.ScopeProfile,
			constant.ScopeEmail,
		},
	)
	assert.String(t, "Alfa Bravo", c["name"].(string))
	assert.String(t, "alfa", c[constant.ClaimPreferredUsername].(string))
	assert.String(t, "alfa@example.test", c[constant.ClaimEmail].(string))
	assert.True(t, c[constant.ClaimEmailVerified].(bool))
}

func TestLocalUserClaimsFallBackToUnverifiedMail(t *testing.T) {
	c := user.New(
		"charlie-identifier",
		"charlie@example.test",
		"hash",
	).IdentityClaims(
		[]string{
			constant.ScopeOpenIdentity,
			constant.ScopeProfile,
			constant.ScopeEmail,
		},
	)
	assert.String(t, "charlie@example.test", c["name"].(string))
	assert.String(
		t,
		"charlie@example.test",
		c[constant.ClaimPreferredUsername].(string),
	)
	assert.False(t, c[constant.ClaimEmailVerified].(bool))
}

func TestUserWithoutNameClaimsAccountAsName(t *testing.T) {
	c := user.NewDirectory(
		"delta-identifier",
		"delta-unique",
		"delta",
		"delta@example.test",
		"",
	).IdentityClaims(
		[]string{constant.ScopeOpenIdentity, constant.ScopeProfile},
	)
	assert.String(t, "delta", c["name"].(string))
}

func TestUserClaimsOnlyWhatScopesGrant(t *testing.T) {
	u := user.NewDirectory(
		"echo-identifier",
		"echo-unique",
		"echo",
		"echo@example.test",
		"Echo Foxtrot",
	)
	assert.Count(t, 0, u.IdentityClaims([]string{constant.ScopeOpenIdentity}))
	profile := u.IdentityClaims(
		[]string{constant.ScopeOpenIdentity, constant.ScopeProfile},
	)
	_, mailed := profile[constant.ClaimEmail]
	assert.False(t, mailed)
	email := u.IdentityClaims(
		[]string{constant.ScopeOpenIdentity, constant.ScopeEmail},
	)
	_, named := email["name"]
	assert.False(t, named)
}

func TestUserWithoutMailClaimsNoMail(t *testing.T) {
	c := user.NewDirectory(
		"golf-identifier",
		"golf-unique",
		"golf",
		"",
		"Golf",
	).IdentityClaims([]string{constant.ScopeOpenIdentity, constant.ScopeEmail})
	assert.Count(t, 0, c)
}
