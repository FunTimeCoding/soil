package passkey_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gogated/unit/base"
	"github.com/go-webauthn/webauthn/protocol"
)

func (t *Tester) Begin(b *base.Server) (string, string) {
	t.t.Helper()
	session, e := b.Service().CreateLoginSession("query")
	assert.FatalOnError(t.t, e)
	assertion, f := b.Service().BeginPasskeySignIn(
		session,
		protocol.MediationDefault,
	)
	assert.FatalOnError(t.t, f)

	return session, assertion.Response.Challenge.String()
}
