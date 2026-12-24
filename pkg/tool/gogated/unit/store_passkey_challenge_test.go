package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gogated/unit/base"
	"testing"
)

func TestPasskeyChallengeTakenOnce(t *testing.T) {
	b := base.New(t)
	session, e := b.Service().CreateLoginSession(t.Context(), "query")
	assert.NoError(t, e)
	assert.NoError(
		t,
		b.Store().SetPasskeyChallenge(t.Context(), session, "challenge"),
	)
	first, f := b.Store().TakePasskeyChallenge(t.Context(), session)
	assert.NoError(t, f)
	again, g := b.Store().TakePasskeyChallenge(t.Context(), session)
	assert.NoError(t, g)
	assert.String(t, "challenge", first)
	assert.String(t, "", again)
}

func TestPasskeyChallengeTakeLeavesOtherSession(t *testing.T) {
	b := base.New(t)
	taken, e := b.Service().CreateLoginSession(t.Context(), "taken")
	assert.NoError(t, e)
	kept, f := b.Service().CreateLoginSession(t.Context(), "kept")
	assert.NoError(t, f)
	assert.NoError(
		t,
		b.Store().SetPasskeyChallenge(t.Context(), taken, "first"),
	)
	assert.NoError(
		t,
		b.Store().SetPasskeyChallenge(t.Context(), kept, "second"),
	)
	first, g := b.Store().TakePasskeyChallenge(t.Context(), taken)
	assert.NoError(t, g)
	second, h := b.Store().TakePasskeyChallenge(t.Context(), kept)
	assert.NoError(t, h)
	assert.String(t, "first", first)
	assert.String(t, "second", second)
}

func TestPasskeyChallengeUnknownSessionEmpty(t *testing.T) {
	result, e := base.New(t).Store().TakePasskeyChallenge(
		t.Context(),
		"missing",
	)
	assert.NoError(t, e)
	assert.String(t, "", result)
}
