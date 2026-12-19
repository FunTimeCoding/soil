package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/passkey_enrolment"
	"github.com/funtimecoding/soil/pkg/tool/gogated/types/user_query"
	"github.com/funtimecoding/soil/pkg/tool/gogated/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/gogated/unit/passkey_tester"
	"testing"
	"time"
)

func TestPasskeyEnrolledThenSignsIn(t *testing.T) {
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
	added, g := b.Service().FinishPasskeyEnrolment(
		administrator.Identifier,
		enrolment,
		"laptop",
		key.Register(
			"laptop-key",
			creation.Response.Challenge.String(),
			b.Issuer(),
		),
	)
	assert.FatalOnError(t, g)
	assert.String(t, "laptop", added.Name)
	handle, h := b.Store().EnsurePasskeyHandle(
		administrator.Identifier,
		"localhost",
	)
	assert.FatalOnError(t, h)
	session, challenge := key.Begin(b)
	u, i := b.Service().FinishPasskeySignIn(
		t.Context(),
		session,
		key.Sign("laptop-key", handle, challenge, b.Issuer(), 1),
	)
	assert.FatalOnError(t, i)
	assert.FatalNotNil(t, u)
	assert.String(t, administrator.Identifier, u.Identifier)
}

func TestPasskeyEnrolmentAsksResidentKeyAndVerification(t *testing.T) {
	b := base.New(t)
	administrator, e := b.Store().User(
		user_query.New().Mail(constant.FixtureMail),
	)
	assert.FatalOnError(t, e)
	creation, _, f := b.Service().BeginPasskeyEnrolment(
		administrator.Identifier,
	)
	assert.FatalOnError(t, f)
	selection := creation.Response.AuthenticatorSelection
	assert.String(t, "required", string(selection.ResidentKey))
	assert.String(t, "required", string(selection.UserVerification))
}

func TestPasskeyEnrolmentExcludesEnrolledKey(t *testing.T) {
	b := base.New(t)
	administrator, e := b.Store().User(
		user_query.New().Mail(constant.FixtureMail),
	)
	assert.FatalOnError(t, e)
	passkey_tester.New(t).Enrol(b, administrator.Identifier, "laptop")
	creation, _, f := b.Service().BeginPasskeyEnrolment(
		administrator.Identifier,
	)
	assert.FatalOnError(t, f)
	assert.Count(t, 1, creation.Response.CredentialExcludeList)
}

func TestPasskeyEnrolmentUsedOnce(t *testing.T) {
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
	response := key.Register(
		"laptop-key",
		creation.Response.Challenge.String(),
		b.Issuer(),
	)
	_, g := b.Service().FinishPasskeyEnrolment(
		administrator.Identifier,
		enrolment,
		"laptop",
		response,
	)
	assert.FatalOnError(t, g)
	_, h := b.Service().FinishPasskeyEnrolment(
		administrator.Identifier,
		enrolment,
		"laptop",
		response,
	)
	assert.True(t, validation.Is(h))
}

func TestPasskeyEnrolmentOfOtherUserRefused(t *testing.T) {
	b := base.New(t)
	key := passkey_tester.New(t)
	administrator, e := b.Store().User(
		user_query.New().Mail(constant.FixtureMail),
	)
	assert.FatalOnError(t, e)
	other, f := b.Store().CreateDirectoryUser(
		"unique-9",
		"other",
		"other@example.test",
		"Other",
	)
	assert.FatalOnError(t, f)
	creation, enrolment, g := b.Service().BeginPasskeyEnrolment(
		administrator.Identifier,
	)
	assert.FatalOnError(t, g)
	response := key.Register(
		"laptop-key",
		creation.Response.Challenge.String(),
		b.Issuer(),
	)
	_, h := b.Service().FinishPasskeyEnrolment(
		other.Identifier,
		enrolment,
		"laptop",
		response,
	)
	assert.True(t, validation.Is(h))
	rows, i := b.Service().UserPasskeys(other.Identifier)
	assert.FatalOnError(t, i)
	assert.Count(t, 0, rows)
	_, j := b.Service().FinishPasskeyEnrolment(
		administrator.Identifier,
		enrolment,
		"laptop",
		response,
	)
	assert.FatalOnError(t, j)
}

func TestPasskeyEnrolmentExpiredRefused(t *testing.T) {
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
	assert.FatalOnError(
		t,
		b.Database().Model(passkey_enrolment.Stub()).
			Where("identifier = ?", enrolment).
			Update(
				constant.CreateTimeColumn,
				time.Now().Add(-2*constant.PasskeyEnrolmentTimeToLive),
			).Error,
	)
	_, g := b.Service().FinishPasskeyEnrolment(
		administrator.Identifier,
		enrolment,
		"laptop",
		key.Register(
			"laptop-key",
			creation.Response.Challenge.String(),
			b.Issuer(),
		),
	)
	assert.True(t, validation.Is(g))
}

func TestPasskeyEnrolmentMalformedResponseRejected(t *testing.T) {
	b := base.New(t)
	administrator, e := b.Store().User(
		user_query.New().Mail(constant.FixtureMail),
	)
	assert.FatalOnError(t, e)
	_, enrolment, f := b.Service().BeginPasskeyEnrolment(
		administrator.Identifier,
	)
	assert.FatalOnError(t, f)
	_, g := b.Service().FinishPasskeyEnrolment(
		administrator.Identifier,
		enrolment,
		"laptop",
		[]byte("{}"),
	)
	assert.True(t, validation.Is(g))
}

func TestPasskeyEnrolmentBlankNameDefaulted(t *testing.T) {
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
	added, g := b.Service().FinishPasskeyEnrolment(
		administrator.Identifier,
		enrolment,
		"  ",
		key.Register(
			"laptop-key",
			creation.Response.Challenge.String(),
			b.Issuer(),
		),
	)
	assert.FatalOnError(t, g)
	assert.String(t, "Passkey", added.Name)
}

func TestPasskeyRenameOnlyOwn(t *testing.T) {
	b := base.New(t)
	administrator, e := b.Store().User(
		user_query.New().Mail(constant.FixtureMail),
	)
	assert.FatalOnError(t, e)
	passkey_tester.New(t).Enrol(b, administrator.Identifier, "laptop")
	rows, f := b.Service().UserPasskeys(administrator.Identifier)
	assert.FatalOnError(t, f)
	identifier := rows[0].Identifier
	assert.True(
		t,
		not_found.Is(b.Service().RenamePasskey("other", identifier, "mine")),
	)
	assert.FatalOnError(
		t,
		b.Service().RenamePasskey(administrator.Identifier, identifier, "desk"),
	)
	renamed, g := b.Service().UserPasskeys(administrator.Identifier)
	assert.FatalOnError(t, g)
	assert.String(t, "desk", renamed[0].Name)
}

func TestPasskeyDeleteOnlyOwn(t *testing.T) {
	b := base.New(t)
	administrator, e := b.Store().User(
		user_query.New().Mail(constant.FixtureMail),
	)
	assert.FatalOnError(t, e)
	passkey_tester.New(t).Enrol(b, administrator.Identifier, "laptop")
	rows, f := b.Service().UserPasskeys(administrator.Identifier)
	assert.FatalOnError(t, f)
	identifier := rows[0].Identifier
	assert.True(t, not_found.Is(b.Service().DeletePasskey("other", identifier)))
	assert.FatalOnError(
		t,
		b.Service().DeletePasskey(administrator.Identifier, identifier),
	)
	left, g := b.Service().UserPasskeys(administrator.Identifier)
	assert.FatalOnError(t, g)
	assert.Count(t, 0, left)
}
