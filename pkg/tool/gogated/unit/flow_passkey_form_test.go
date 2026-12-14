package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/unit/flow_tester"
	"testing"
)

func TestLoginPageOffersPasskey(t *testing.T) {
	o := flow_tester.New(t)
	reg := o.Register([]string{"https://localhost/callback"})
	_, body := o.Login(
		reg.ClientIdentifier,
		"https://localhost/callback",
		constant.FixtureMail,
		"wrong",
		constant.SourceLocal,
	)
	assert.StringContains(t, `action="/authorize/passkey/finish"`, body)
	assert.StringContains(t, `name="credential"`, body)
	assert.StringContains(t, `'/authorize/passkey/begin'`, body)
	assert.StringContains(
		t,
		`<div class="grid"><button type="submit">Sign in</button><button id="passkey-button" type="button" class="secondary">Sign in with a passkey</button></div>`,
		body,
	)
	assert.StringContains(t, `autocomplete="username webauthn"`, body)
	assert.StringContains(t, "isConditionalMediationAvailable", body)
}
