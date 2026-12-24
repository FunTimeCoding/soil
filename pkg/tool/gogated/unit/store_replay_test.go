package unit

import (
	"authelia.com/provider/oauth2"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/used_challenge"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/used_nonce"
	"github.com/funtimecoding/soil/pkg/tool/gogated/unit/base"
	"testing"
	"time"
)

func TestPKCEChallengeReuseRefused(t *testing.T) {
	s := base.New(t).Store()
	later := time.Now().Add(time.Hour)
	assert.NoError(
		t,
		s.SetPKCEChallengeUsed(t.Context(), "alfa", "challenge", later),
	)
	assert.ErrorIs(
		t,
		s.SetPKCEChallengeUsed(t.Context(), "alfa", "challenge", later),
		oauth2.ErrPKCEChallengeReused,
	)
}

func TestPKCEChallengeOfOtherClientAccepted(t *testing.T) {
	s := base.New(t).Store()
	later := time.Now().Add(time.Hour)
	assert.NoError(
		t,
		s.SetPKCEChallengeUsed(t.Context(), "alfa", "challenge", later),
	)
	assert.NoError(
		t,
		s.SetPKCEChallengeUsed(t.Context(), "bravo", "challenge", later),
	)
}

func TestPKCEChallengeExpiredAccepted(t *testing.T) {
	s := base.New(t).Store()
	assert.NoError(
		t,
		s.SetPKCEChallengeUsed(
			t.Context(),
			"alfa",
			"challenge",
			time.Now().Add(-time.Minute),
		),
	)
	later := time.Now().Add(time.Hour)
	assert.NoError(
		t,
		s.SetPKCEChallengeUsed(t.Context(), "alfa", "challenge", later),
	)
	assert.ErrorIs(
		t,
		s.SetPKCEChallengeUsed(t.Context(), "alfa", "challenge", later),
		oauth2.ErrPKCEChallengeReused,
	)
}

func TestNonceReuseRefused(t *testing.T) {
	s := base.New(t).Store()
	later := time.Now().Add(time.Hour)
	assert.NoError(
		t,
		s.SetOpenIDConnectNonceUsed(t.Context(), "alfa", "nonce", later),
	)
	assert.ErrorIs(
		t,
		s.SetOpenIDConnectNonceUsed(t.Context(), "alfa", "nonce", later),
		oauth2.ErrOpenIDConnectNonceReused,
	)
}

func TestNonceAndChallengeKeptApart(t *testing.T) {
	s := base.New(t).Store()
	later := time.Now().Add(time.Hour)
	assert.NoError(
		t,
		s.SetPKCEChallengeUsed(t.Context(), "alfa", "value", later),
	)
	assert.NoError(
		t,
		s.SetOpenIDConnectNonceUsed(t.Context(), "alfa", "value", later),
	)
}

func TestCleanExpiredUsedChallengesKeepsFresh(t *testing.T) {
	b := base.New(t)
	s := b.Store()
	assert.NoError(
		t,
		s.SetPKCEChallengeUsed(
			t.Context(),
			"alfa",
			"stale",
			time.Now().Add(-time.Minute),
		),
	)
	assert.NoError(
		t,
		s.SetPKCEChallengeUsed(
			t.Context(),
			"alfa",
			"fresh",
			time.Now().Add(time.Hour),
		),
	)
	assert.NoError(t, s.CleanExpiredUsedChallenges(t.Context()))
	var rows []used_challenge.UsedChallenge
	assert.NoError(t, b.Database().Find(&rows).Error)
	assert.Count(t, 1, rows)
	assert.String(t, "fresh", rows[0].Value)
}

func TestCleanExpiredUsedNoncesKeepsFresh(t *testing.T) {
	b := base.New(t)
	s := b.Store()
	assert.NoError(
		t,
		s.SetOpenIDConnectNonceUsed(
			t.Context(),
			"alfa",
			"stale",
			time.Now().Add(-time.Minute),
		),
	)
	assert.NoError(
		t,
		s.SetOpenIDConnectNonceUsed(
			t.Context(),
			"alfa",
			"fresh",
			time.Now().Add(time.Hour),
		),
	)
	assert.NoError(t, s.CleanExpiredUsedNonces(t.Context()))
	var rows []used_nonce.UsedNonce
	assert.NoError(t, b.Database().Find(&rows).Error)
	assert.Count(t, 1, rows)
	assert.String(t, "fresh", rows[0].Value)
}
