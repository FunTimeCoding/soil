package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gogate/unit/sign_in_tester"
	"testing"
)

func TestLoginKeepsSignInAndNamesUser(t *testing.T) {
	o := sign_in_tester.New(t)
	name, e := o.Login()
	assert.FatalOnError(t, e)
	assert.String(t, "admin@test.internal", name)
	_, found, f := o.Store.FindToken(t.Context())
	assert.FatalOnError(t, f)
	assert.True(t, found)
}

func TestStatusAsksGateWhoIsSignedIn(t *testing.T) {
	o := sign_in_tester.New(t)
	_, e := o.Login()
	assert.FatalOnError(t, e)
	name, since, f := o.SignIn.Status(t.Context())
	assert.FatalOnError(t, f)
	assert.String(t, "admin@test.internal", name)
	assert.False(t, since.IsZero())
	assert.Count(t, 2, o.Store.Saved())
}

func TestLogoutForgetsSignIn(t *testing.T) {
	o := sign_in_tester.New(t)
	_, e := o.Login()
	assert.FatalOnError(t, e)
	found, f := o.SignIn.Logout(t.Context())
	assert.FatalOnError(t, f)
	assert.True(t, found)
	_, _, g := o.SignIn.Status(t.Context())
	assert.String(
		t,
		join.Empty("not signed in at ", o.Gate.Issuer(), ": run gogate login"),
		g.Error(),
	)
}
