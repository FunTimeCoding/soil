package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/tool/gogated/unit/base"
	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"testing"
)

func TestPasskeySignInBeginStoresChallenge(t *testing.T) {
	b := base.New(t)
	session, e := b.Service().CreateLoginSession("query")
	assert.FatalOnError(t, e)
	assertion, f := b.Service().BeginPasskeySignIn(
		session,
		protocol.MediationDefault,
	)
	assert.FatalOnError(t, f)
	stored, g := b.Store().TakePasskeyChallenge(session)
	assert.FatalOnError(t, g)
	var result webauthn.SessionData
	assert.FatalOnError(t, notation.Decode(stored, &result))
	assert.String(t, assertion.Response.Challenge.String(), result.Challenge)
	assert.Count(t, 0, result.UserID)
	assert.String(t, "localhost", assertion.Response.RelyingPartyID)
	assert.String(t, "required", string(assertion.Response.UserVerification))
	assert.String(t, "", string(assertion.Mediation))
}

func TestPasskeySignInConditionalBeginAsksAutofill(t *testing.T) {
	b := base.New(t)
	session, e := b.Service().CreateLoginSession("query")
	assert.FatalOnError(t, e)
	assertion, f := b.Service().BeginPasskeySignIn(
		session,
		protocol.MediationConditional,
	)
	assert.FatalOnError(t, f)
	assert.String(t, "conditional", string(assertion.Mediation))
}

func TestPasskeySignInBeginUnknownSessionNotFound(t *testing.T) {
	_, e := base.New(t).Service().BeginPasskeySignIn(
		"missing",
		protocol.MediationDefault,
	)
	assert.True(t, not_found.Is(e))
}
