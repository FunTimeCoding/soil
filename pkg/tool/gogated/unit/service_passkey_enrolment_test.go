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
		t.Context(),
		user_query.New().Mail(constant.FixtureMail),
	)
	assert.NoError(t, e)
	creation, enrolment, f := b.Service().BeginPasskeyEnrolment(
		t.Context(),
		administrator.Identifier,
	)
	assert.NoError(t, f)
	added, g := b.Service().FinishPasskeyEnrolment(
		t.Context(),
		administrator.Identifier,
		enrolment,
		"laptop",
		key.Register(
			"laptop-key",
			creation.Response.Challenge.String(),
			b.Issuer(),
		),
	)
	assert.NoError(t, g)
	assert.String(t, "laptop", added.Name)
	handle, h := b.Store().EnsurePasskeyHandle(
		t.Context(),
		administrator.Identifier,
		"localhost",
	)
	assert.NoError(t, h)
	session, challenge := key.Begin(b)
	u, i := b.Service().FinishPasskeyAuthentication(
		t.Context(),
		session,
		key.Sign("laptop-key", handle, challenge, b.Issuer(), 1),
	)
	assert.NoError(t, i)
	assert.FatalNotNil(t, u)
	assert.String(t, administrator.Identifier, u.Identifier)
}

func TestPasskeyEnrolmentAsksResidentKeyAndVerification(t *testing.T) {
	b := base.New(t)
	administrator, e := b.Store().User(
		t.Context(),
		user_query.New().Mail(constant.FixtureMail),
	)
	assert.NoError(t, e)
	creation, _, f := b.Service().BeginPasskeyEnrolment(
		t.Context(),
		administrator.Identifier,
	)
	assert.NoError(t, f)
	selection := creation.Response.AuthenticatorSelection
	assert.String(t, "required", string(selection.ResidentKey))
	assert.String(t, "required", string(selection.UserVerification))
}

func TestPasskeyEnrolmentExcludesEnrolledKey(t *testing.T) {
	b := base.New(t)
	administrator, e := b.Store().User(
		t.Context(),
		user_query.New().Mail(constant.FixtureMail),
	)
	assert.NoError(t, e)
	passkey_tester.New(t).Enrol(b, administrator.Identifier, "laptop")
	creation, _, f := b.Service().BeginPasskeyEnrolment(
		t.Context(),
		administrator.Identifier,
	)
	assert.NoError(t, f)
	assert.Count(t, 1, creation.Response.CredentialExcludeList)
}

func TestPasskeyEnrolmentUsedOnce(t *testing.T) {
	b := base.New(t)
	key := passkey_tester.New(t)
	administrator, e := b.Store().User(
		t.Context(),
		user_query.New().Mail(constant.FixtureMail),
	)
	assert.NoError(t, e)
	creation, enrolment, f := b.Service().BeginPasskeyEnrolment(
		t.Context(),
		administrator.Identifier,
	)
	assert.NoError(t, f)
	response := key.Register(
		"laptop-key",
		creation.Response.Challenge.String(),
		b.Issuer(),
	)
	_, g := b.Service().FinishPasskeyEnrolment(
		t.Context(),
		administrator.Identifier,
		enrolment,
		"laptop",
		response,
	)
	assert.NoError(t, g)
	_, h := b.Service().FinishPasskeyEnrolment(
		t.Context(),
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
		t.Context(),
		user_query.New().Mail(constant.FixtureMail),
	)
	assert.NoError(t, e)
	other, f := b.Store().CreateDirectoryUser(
		t.Context(),
		"unique-9",
		"other",
		"other@example.test",
		"Other",
	)
	assert.NoError(t, f)
	creation, enrolment, g := b.Service().BeginPasskeyEnrolment(
		t.Context(),
		administrator.Identifier,
	)
	assert.NoError(t, g)
	response := key.Register(
		"laptop-key",
		creation.Response.Challenge.String(),
		b.Issuer(),
	)
	_, h := b.Service().FinishPasskeyEnrolment(
		t.Context(),
		other.Identifier,
		enrolment,
		"laptop",
		response,
	)
	assert.True(t, validation.Is(h))
	rows, i := b.Service().UserPasskeys(t.Context(), other.Identifier)
	assert.NoError(t, i)
	assert.Count(t, 0, rows)
	_, j := b.Service().FinishPasskeyEnrolment(
		t.Context(),
		administrator.Identifier,
		enrolment,
		"laptop",
		response,
	)
	assert.NoError(t, j)
}

func TestPasskeyEnrolmentExpiredRefused(t *testing.T) {
	b := base.New(t)
	key := passkey_tester.New(t)
	administrator, e := b.Store().User(
		t.Context(),
		user_query.New().Mail(constant.FixtureMail),
	)
	assert.NoError(t, e)
	creation, enrolment, f := b.Service().BeginPasskeyEnrolment(
		t.Context(),
		administrator.Identifier,
	)
	assert.NoError(t, f)
	assert.NoError(
		t,
		b.Database().Model(passkey_enrolment.Stub()).
			Where("identifier = ?", enrolment).
			Update(
				constant.CreateTimeColumn,
				time.Now().Add(-2*constant.PasskeyEnrolmentLifetime),
			).Error,
	)
	_, g := b.Service().FinishPasskeyEnrolment(
		t.Context(),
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
		t.Context(),
		user_query.New().Mail(constant.FixtureMail),
	)
	assert.NoError(t, e)
	_, enrolment, f := b.Service().BeginPasskeyEnrolment(
		t.Context(),
		administrator.Identifier,
	)
	assert.NoError(t, f)
	_, g := b.Service().FinishPasskeyEnrolment(
		t.Context(),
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
		t.Context(),
		user_query.New().Mail(constant.FixtureMail),
	)
	assert.NoError(t, e)
	creation, enrolment, f := b.Service().BeginPasskeyEnrolment(
		t.Context(),
		administrator.Identifier,
	)
	assert.NoError(t, f)
	added, g := b.Service().FinishPasskeyEnrolment(
		t.Context(),
		administrator.Identifier,
		enrolment,
		"  ",
		key.Register(
			"laptop-key",
			creation.Response.Challenge.String(),
			b.Issuer(),
		),
	)
	assert.NoError(t, g)
	assert.String(t, "Passkey", added.Name)
}

func TestPasskeyRenameOnlyOwn(t *testing.T) {
	b := base.New(t)
	administrator, e := b.Store().User(
		t.Context(),
		user_query.New().Mail(constant.FixtureMail),
	)
	assert.NoError(t, e)
	passkey_tester.New(t).Enrol(b, administrator.Identifier, "laptop")
	rows, f := b.Service().UserPasskeys(t.Context(), administrator.Identifier)
	assert.NoError(t, f)
	identifier := rows[0].Identifier
	assert.True(
		t,
		not_found.Is(
			b.Service().RenamePasskey(t.Context(), "other", identifier, "mine"),
		),
	)
	assert.NoError(
		t,
		b.Service().RenamePasskey(
			t.Context(),
			administrator.Identifier,
			identifier,
			"desk",
		),
	)
	renamed, g := b.Service().UserPasskeys(
		t.Context(),
		administrator.Identifier,
	)
	assert.NoError(t, g)
	assert.String(t, "desk", renamed[0].Name)
}

func TestPasskeyDeleteOnlyOwn(t *testing.T) {
	b := base.New(t)
	administrator, e := b.Store().User(
		t.Context(),
		user_query.New().Mail(constant.FixtureMail),
	)
	assert.NoError(t, e)
	passkey_tester.New(t).Enrol(b, administrator.Identifier, "laptop")
	rows, f := b.Service().UserPasskeys(t.Context(), administrator.Identifier)
	assert.NoError(t, f)
	identifier := rows[0].Identifier
	assert.True(
		t,
		not_found.Is(
			b.Service().DeletePasskey(t.Context(), "other", identifier),
		),
	)
	assert.NoError(
		t,
		b.Service().DeletePasskey(
			t.Context(),
			administrator.Identifier,
			identifier,
		),
	)
	left, g := b.Service().UserPasskeys(t.Context(), administrator.Identifier)
	assert.NoError(t, g)
	assert.Count(t, 0, left)
}
