package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/unit/flow_tester"
	"testing"
)

func TestLoginPageOffersPasskey(t *testing.T) {
	o := flow_tester.New(t)
	reg := o.Register([]string{"http://localhost/callback"})
	_, body := o.Login(
		reg.ClientIdentifier,
		"http://localhost/callback",
		constant.FixtureMail,
		"wrong",
		constant.SourceLocal,
	)
	assert.StringContains(t, `action="/authorize/passkey/finish"`, body)
	assert.StringContains(t, `name="credential"`, body)
	assert.StringContains(t, `fetch('/authorize/passkey/begin'`, body)
	assert.StringContains(t, "Sign in with a passkey", body)
}
