package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gogate/unit/login_tester"
	"testing"
)

func TestLoginKeepsSignInAndNamesUser(t *testing.T) {
	o := login_tester.New(t)
	name, e := o.Login()
	assert.NoError(t, e)
	assert.String(t, "admin@test.internal", name)
	_, found, f := o.Store.FindToken(t.Context())
	assert.NoError(t, f)
	assert.True(t, found)
}

func TestStatusAsksGateWhoIsSignedIn(t *testing.T) {
	o := login_tester.New(t)
	_, e := o.Login()
	assert.NoError(t, e)
	name, since, f := o.Client.Status(t.Context())
	assert.NoError(t, f)
	assert.String(t, "admin@test.internal", name)
	assert.False(t, since.IsZero())
	assert.Count(t, 2, o.Store.Saved())
}

func TestLogoutForgetsSignIn(t *testing.T) {
	o := login_tester.New(t)
	_, e := o.Login()
	assert.NoError(t, e)
	found, f := o.Client.Logout(t.Context())
	assert.NoError(t, f)
	assert.True(t, found)
	_, _, g := o.Client.Status(t.Context())
	assert.String(
		t,
		join.Empty(
			"not authenticated at ",
			o.Gate.Issuer(),
			": run gogate login",
		),
		g.Error(),
	)
}
