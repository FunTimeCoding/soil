package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/directory/mock_client"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/types/user_query"
	"github.com/funtimecoding/soil/pkg/tool/gogated/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/gogated/unit/passkey_tester"
	"testing"
)

func TestPasskeySignInFinishSignsInOwner(t *testing.T) {
	b := base.New(t)
	key := passkey_tester.New(t)
	administrator, e := b.Store().User(
		user_query.New().Mail(constant.FixtureMail),
	)
	assert.FatalOnError(t, e)
	handle := key.Enrol(b, administrator.Identifier, "laptop")
	session, challenge := key.Begin(b)
	u, f := b.Service().FinishPasskeySignIn(
		t.Context(),
		session,
		key.Sign("laptop", handle, challenge, b.Issuer(), 4),
	)
	assert.FatalOnError(t, f)
	assert.FatalNotNil(t, u)
	assert.String(t, administrator.Identifier, u.Identifier)
	rows, g := b.Store().UserPasskeys(administrator.Identifier, "localhost")
	assert.FatalOnError(t, g)
	assert.Integer(t, 4, int(rows[0].SignCount))
}

func TestPasskeySignInResponseUsedOnce(t *testing.T) {
	b := base.New(t)
	key := passkey_tester.New(t)
	administrator, e := b.Store().User(
		user_query.New().Mail(constant.FixtureMail),
	)
	assert.FatalOnError(t, e)
	handle := key.Enrol(b, administrator.Identifier, "laptop")
	session, challenge := key.Begin(b)
	response := key.Sign("laptop", handle, challenge, b.Issuer(), 4)
	_, f := b.Service().FinishPasskeySignIn(t.Context(), session, response)
	assert.FatalOnError(t, f)
	again, g := b.Service().FinishPasskeySignIn(t.Context(), session, response)
	assert.FatalOnError(t, g)
	assert.Nil(t, again)
}

func TestPasskeySignInOtherKeyRejected(t *testing.T) {
	b := base.New(t)
	administrator, e := b.Store().User(
		user_query.New().Mail(constant.FixtureMail),
	)
	assert.FatalOnError(t, e)
	handle := passkey_tester.New(t).Enrol(b, administrator.Identifier, "laptop")
	other := passkey_tester.New(t)
	session, challenge := other.Begin(b)
	u, f := b.Service().FinishPasskeySignIn(
		t.Context(),
		session,
		other.Sign("laptop", handle, challenge, b.Issuer(), 4),
	)
	assert.FatalOnError(t, f)
	assert.Nil(t, u)
}

func TestPasskeySignInSignCountReplayRejected(t *testing.T) {
	b := base.New(t)
	key := passkey_tester.New(t)
	administrator, e := b.Store().User(
		user_query.New().Mail(constant.FixtureMail),
	)
	assert.FatalOnError(t, e)
	handle := key.Enrol(b, administrator.Identifier, "laptop")
	session, challenge := key.Begin(b)
	u, f := b.Service().FinishPasskeySignIn(
		t.Context(),
		session,
		key.Sign("laptop", handle, challenge, b.Issuer(), 2),
	)
	assert.FatalOnError(t, f)
	assert.Nil(t, u)
	rows, g := b.Store().UserPasskeys(administrator.Identifier, "localhost")
	assert.FatalOnError(t, g)
	assert.True(t, rows[0].CloneWarning)
}

func TestPasskeySignInCopiedKeyStaysRefused(t *testing.T) {
	b := base.New(t)
	key := passkey_tester.New(t)
	administrator, e := b.Store().User(
		user_query.New().Mail(constant.FixtureMail),
	)
	assert.FatalOnError(t, e)
	handle := key.Enrol(b, administrator.Identifier, "laptop")
	session, challenge := key.Begin(b)
	_, f := b.Service().FinishPasskeySignIn(
		t.Context(),
		session,
		key.Sign("laptop", handle, challenge, b.Issuer(), 2),
	)
	assert.FatalOnError(t, f)
	later, again := key.Begin(b)
	u, g := b.Service().FinishPasskeySignIn(
		t.Context(),
		later,
		key.Sign("laptop", handle, again, b.Issuer(), 9),
	)
	assert.FatalOnError(t, g)
	assert.Nil(t, u)
}

func TestPasskeySignInCountStayingZeroAccepted(t *testing.T) {
	b := base.New(t)
	key := passkey_tester.New(t)
	administrator, e := b.Store().User(
		user_query.New().Mail(constant.FixtureMail),
	)
	assert.FatalOnError(t, e)
	creation, enrolment, f := b.Service().BeginPasskeyEnrolment(
		administrator.Identifier,
	)
	assert.FatalOnError(t, f)
	_, g := b.Service().FinishPasskeyEnrolment(
		administrator.Identifier,
		enrolment,
		"phone",
		key.Register(
			"phone-key",
			creation.Response.Challenge.String(),
			b.Issuer(),
		),
	)
	assert.FatalOnError(t, g)
	handle, h := b.Store().EnsurePasskeyHandle(
		administrator.Identifier,
		"localhost",
	)
	assert.FatalOnError(t, h)

	for range 2 {
		session, challenge := key.Begin(b)
		u, i := b.Service().FinishPasskeySignIn(
			t.Context(),
			session,
			key.Sign("phone-key", handle, challenge, b.Issuer(), 0),
		)
		assert.FatalOnError(t, i)
		assert.FatalNotNil(t, u)
	}
}

func TestPasskeySignInUnknownHandleRejected(t *testing.T) {
	b := base.New(t)
	key := passkey_tester.New(t)
	administrator, e := b.Store().User(
		user_query.New().Mail(constant.FixtureMail),
	)
	assert.FatalOnError(t, e)
	key.Enrol(b, administrator.Identifier, "laptop")
	session, challenge := key.Begin(b)
	u, f := b.Service().FinishPasskeySignIn(
		t.Context(),
		session,
		key.Sign("laptop", []byte("unknown"), challenge, b.Issuer(), 4),
	)
	assert.FatalOnError(t, f)
	assert.Nil(t, u)
}

func TestPasskeySignInMalformedResponseRejected(t *testing.T) {
	b := base.New(t)
	session, _ := passkey_tester.New(t).Begin(b)
	u, e := b.Service().FinishPasskeySignIn(t.Context(), session, []byte("{}"))
	assert.FatalOnError(t, e)
	assert.Nil(t, u)
}

func TestPasskeySignInRemovedDirectoryMemberRefused(t *testing.T) {
	d := mock_client.New("")
	d.AddEntry("unique-1", "member", "member@example.test", "secret", true)
	b := base.New(t, base.WithDirectory(d))
	key := passkey_tester.New(t)
	member, e := b.Store().CreateDirectoryUser(
		"unique-1",
		"member",
		"member@example.test",
		"Member",
	)
	assert.FatalOnError(t, e)
	handle := key.Enrol(b, member.Identifier, "laptop")
	d.SetMember("member", false)
	session, challenge := key.Begin(b)
	u, f := b.Service().FinishPasskeySignIn(
		t.Context(),
		session,
		key.Sign("laptop", handle, challenge, b.Issuer(), 4),
	)
	assert.FatalOnError(t, f)
	assert.Nil(t, u)
}
