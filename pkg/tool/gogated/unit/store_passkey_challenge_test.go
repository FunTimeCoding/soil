package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gogated/unit/base"
	"testing"
)

func TestPasskeyChallengeTakenOnce(t *testing.T) {
	b := base.New(t)
	session, e := b.Service().CreateLoginSession("query")
	assert.FatalOnError(t, e)
	assert.FatalOnError(t, b.Store().SetPasskeyChallenge(session, "challenge"))
	first, f := b.Store().TakePasskeyChallenge(session)
	assert.FatalOnError(t, f)
	again, g := b.Store().TakePasskeyChallenge(session)
	assert.FatalOnError(t, g)
	assert.String(t, "challenge", first)
	assert.String(t, "", again)
}

func TestPasskeyChallengeTakeLeavesOtherSession(t *testing.T) {
	b := base.New(t)
	taken, e := b.Service().CreateLoginSession("taken")
	assert.FatalOnError(t, e)
	kept, f := b.Service().CreateLoginSession("kept")
	assert.FatalOnError(t, f)
	assert.FatalOnError(t, b.Store().SetPasskeyChallenge(taken, "first"))
	assert.FatalOnError(t, b.Store().SetPasskeyChallenge(kept, "second"))
	first, g := b.Store().TakePasskeyChallenge(taken)
	assert.FatalOnError(t, g)
	second, h := b.Store().TakePasskeyChallenge(kept)
	assert.FatalOnError(t, h)
	assert.String(t, "first", first)
	assert.String(t, "second", second)
}

func TestPasskeyChallengeUnknownSessionEmpty(t *testing.T) {
	result, e := base.New(t).Store().TakePasskeyChallenge("missing")
	assert.FatalOnError(t, e)
	assert.String(t, "", result)
}
