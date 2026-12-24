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
	session, e := b.Service().CreateLoginSession(t.Context(), "query")
	assert.NoError(t, e)
	assertion, f := b.Service().BeginPasskeyAuthentication(
		t.Context(),
		session,
		protocol.MediationDefault,
	)
	assert.NoError(t, f)
	stored, g := b.Store().TakePasskeyChallenge(t.Context(), session)
	assert.NoError(t, g)
	var result webauthn.SessionData
	assert.NoError(t, notation.Decode(stored, &result))
	assert.String(t, assertion.Response.Challenge.String(), result.Challenge)
	assert.Count(t, 0, result.UserID)
	assert.String(t, "localhost", assertion.Response.RelyingPartyID)
	assert.String(t, "required", string(assertion.Response.UserVerification))
	assert.String(t, "", string(assertion.Mediation))
}

func TestPasskeySignInConditionalBeginAsksAutofill(t *testing.T) {
	b := base.New(t)
	session, e := b.Service().CreateLoginSession(t.Context(), "query")
	assert.NoError(t, e)
	assertion, f := b.Service().BeginPasskeyAuthentication(
		t.Context(),
		session,
		protocol.MediationConditional,
	)
	assert.NoError(t, f)
	assert.String(t, "conditional", string(assertion.Mediation))
}

func TestPasskeySignInBeginUnknownSessionNotFound(t *testing.T) {
	_, e := base.New(t).Service().BeginPasskeyAuthentication(
		t.Context(),
		"missing",
		protocol.MediationDefault,
	)
	assert.True(t, not_found.Is(e))
}
