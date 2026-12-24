package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/passkey"
	"github.com/funtimecoding/soil/pkg/tool/gogated/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/gogated/unit/passkey_tester"
	"testing"
	"time"
)

func TestPasskeyHandleStablePerUser(t *testing.T) {
	s := base.New(t).Store()
	first, e := s.EnsurePasskeyHandle(t.Context(), "user-1", "localhost")
	assert.NoError(t, e)
	again, f := s.EnsurePasskeyHandle(t.Context(), "user-1", "localhost")
	assert.NoError(t, f)
	other, g := s.EnsurePasskeyHandle(t.Context(), "user-2", "localhost")
	assert.NoError(t, g)
	assert.Count(t, 64, first)
	assert.Bytes(t, first, again)
	assert.Count(t, 64, other)
	assert.False(t, string(first) == string(other))
}

func TestPasskeyOwnerFoundByHandle(t *testing.T) {
	s := base.New(t).Store()
	handle, e := s.EnsurePasskeyHandle(t.Context(), "user-1", "localhost")
	assert.NoError(t, e)
	owner, f := s.PasskeyOwner(t.Context(), "localhost", handle)
	assert.NoError(t, f)
	assert.String(t, "user-1", owner)
}

func TestPasskeyOwnerUnknownHandleNotFound(t *testing.T) {
	s := base.New(t).Store()
	_, e := s.PasskeyOwner(t.Context(), "localhost", []byte("unknown"))
	assert.True(t, not_found.Is(e))
}

func TestPasskeyOwnerOtherDomainNotFound(t *testing.T) {
	s := base.New(t).Store()
	handle, e := s.EnsurePasskeyHandle(t.Context(), "user-1", "localhost")
	assert.NoError(t, e)
	_, f := s.PasskeyOwner(t.Context(), "gate.example", handle)
	assert.True(t, not_found.Is(f))
}

func TestUserPasskeysOnlyOwnInDomain(t *testing.T) {
	s := base.New(t).Store()
	credential := passkey_tester.New(t)
	now := time.Now()
	assert.NoError(
		t,
		s.CreatePasskey(
			t.Context(),
			passkey.New(
				credential.Credential("own"),
				"localhost",
				"user-1",
				"laptop",
				now,
			),
		),
	)
	assert.NoError(
		t,
		s.CreatePasskey(
			t.Context(),
			passkey.New(
				credential.Credential("other"),
				"localhost",
				"user-2",
				"phone",
				now,
			),
		),
	)
	assert.NoError(
		t,
		s.CreatePasskey(
			t.Context(),
			passkey.New(
				credential.Credential("moved"),
				"gate.example",
				"user-1",
				"key",
				now,
			),
		),
	)
	result, e := s.UserPasskeys(t.Context(), "user-1", "localhost")
	assert.NoError(t, e)
	assert.Count(t, 1, result)
	assert.String(t, "laptop", result[0].Name)
}

func TestPasskeyCredentialRoundTrip(t *testing.T) {
	s := base.New(t).Store()
	c := passkey_tester.New(t).Credential("round")
	assert.NoError(
		t,
		s.CreatePasskey(
			t.Context(),
			passkey.New(c, "localhost", "user-1", "laptop", time.Now()),
		),
	)
	result, e := s.UserPasskeys(t.Context(), "user-1", "localhost")
	assert.NoError(t, e)
	assert.Count(t, 1, result)
	assert.Exported(t, *c, result[0].Credential())
}

func TestPasskeyUseNotRecreatingDeleted(t *testing.T) {
	s := base.New(t).Store()
	c := passkey_tester.New(t).Credential("gone")
	p := passkey.New(c, "localhost", "user-1", "laptop", time.Now())
	assert.NoError(t, s.CreatePasskey(t.Context(), p))
	found, e := s.DeletePasskey(t.Context(), "user-1", p.Identifier)
	assert.NoError(t, e)
	assert.True(t, found)
	p.RecordUse(c, time.Now())
	assert.NoError(t, s.RecordPasskeyUse(t.Context(), p))
	result, f := s.UserPasskeys(t.Context(), "user-1", "localhost")
	assert.NoError(t, f)
	assert.Count(t, 0, result)
}

func TestPasskeyUseRecorded(t *testing.T) {
	s := base.New(t).Store()
	c := passkey_tester.New(t).Credential("used")
	p := passkey.New(c, "localhost", "user-1", "laptop", time.Now())
	assert.NoError(t, s.CreatePasskey(t.Context(), p))
	c.Authenticator.SignCount = 8
	c.Flags.BackupState = false
	c.Authenticator.CloneWarning = true
	useTime := time.Now().Add(time.Hour)
	p.RecordUse(c, useTime)
	assert.NoError(t, s.RecordPasskeyUse(t.Context(), p))
	result, e := s.UserPasskeys(t.Context(), "user-1", "localhost")
	assert.NoError(t, e)
	assert.Count(t, 1, result)
	assert.Integer(t, 8, int(result[0].SignCount))
	assert.False(t, result[0].BackupState)
	assert.True(t, result[0].CloneWarning)
	assert.True(t, result[0].LastUseTime.Equal(useTime))
}
