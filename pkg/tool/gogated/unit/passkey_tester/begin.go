package passkey_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gogated/unit/base"
	"github.com/go-webauthn/webauthn/protocol"
)

func (t *Tester) Begin(b *base.Server) (string, string) {
	t.t.Helper()
	session, e := b.Service().CreateLoginSession(t.t.Context(), "query")
	assert.NoError(t.t, e)
	assertion, f := b.Service().BeginPasskeyAuthentication(
		t.t.Context(),
		session,
		protocol.MediationDefault,
	)
	assert.NoError(t.t, f)

	return session, assertion.Response.Challenge.String()
}
