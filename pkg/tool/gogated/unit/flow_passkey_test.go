package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/unit/flow_tester"
	"github.com/funtimecoding/soil/pkg/tool/gogated/unit/passkey_tester"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
	"net/url"
	"testing"
)

func TestPasskeySignInRedirectsWithCode(t *testing.T) {
	o := flow_tester.New(t)
	reg := o.Register([]string{"https://localhost/callback"})
	key := passkey_tester.New(t)
	handle := key.Enrol(o.Base(), o.AdministratorIdentifier(), "laptop")
	login := o.OpenLogin(reg.ClientIdentifier, "https://localhost/callback")
	status, location, _ := o.PasskeyFinish(
		login,
		key.Sign(
			"laptop",
			handle,
			o.PasskeyChallenge(login),
			o.Base().Issuer(),
			4,
		),
	)
	assert.Integer(t, http.StatusSeeOther, status)
	back, e := url.Parse(location)
	assert.FatalOnError(t, e)
	assert.String(t, "localhost", back.Host)
	assert.String(t, "/callback", back.Path)
	assert.True(t, back.Query().Get(webConstant.CodeParameter) != "")
}

func TestPasskeyBeginConditionalForAutofill(t *testing.T) {
	o := flow_tester.New(t)
	reg := o.Register([]string{"https://localhost/callback"})
	login := o.OpenLogin(reg.ClientIdentifier, "https://localhost/callback")
	assert.String(t, "conditional", o.PasskeyMediation(login, "conditional"))
}

func TestPasskeyBeginOtherMediationIsModal(t *testing.T) {
	o := flow_tester.New(t)
	reg := o.Register([]string{"https://localhost/callback"})
	login := o.OpenLogin(reg.ClientIdentifier, "https://localhost/callback")
	assert.String(t, "", o.PasskeyMediation(login, "silent"))
}

func TestPasskeyRejectionRendersLoginForm(t *testing.T) {
	o := flow_tester.New(t)
	reg := o.Register([]string{"https://localhost/callback"})
	handle := passkey_tester.New(t).Enrol(
		o.Base(),
		o.AdministratorIdentifier(),
		"laptop",
	)
	login := o.OpenLogin(reg.ClientIdentifier, "https://localhost/callback")
	status, _, body := o.PasskeyFinish(
		login,
		passkey_tester.New(t).Sign(
			"laptop",
			handle,
			o.PasskeyChallenge(login),
			o.Base().Issuer(),
			4,
		),
	)
	assert.Integer(t, http.StatusOK, status)
	assert.StringContains(t, "That passkey was not accepted", body)
}

func TestPasskeySignInEndsLoginSession(t *testing.T) {
	o := flow_tester.New(t)
	reg := o.Register([]string{"https://localhost/callback"})
	key := passkey_tester.New(t)
	handle := key.Enrol(o.Base(), o.AdministratorIdentifier(), "laptop")
	login := o.OpenLogin(reg.ClientIdentifier, "https://localhost/callback")
	status, _, _ := o.PasskeyFinish(
		login,
		key.Sign(
			"laptop",
			handle,
			o.PasskeyChallenge(login),
			o.Base().Issuer(),
			4,
		),
	)
	assert.Integer(t, http.StatusSeeOther, status)
	again, _ := o.PostLogin(
		login,
		constant.FixtureMail,
		constant.FixturePassword,
		constant.SourceLocal,
	)
	assert.Integer(t, http.StatusBadRequest, again)
}

func TestPasswordSignInEndsLoginSession(t *testing.T) {
	o := flow_tester.New(t)
	reg := o.Register([]string{"https://localhost/callback"})
	login := o.OpenLogin(reg.ClientIdentifier, "https://localhost/callback")
	first, _ := o.PostLogin(
		login,
		constant.FixtureMail,
		constant.FixturePassword,
		constant.SourceLocal,
	)
	assert.Integer(t, http.StatusSeeOther, first)
	again, _ := o.PostLogin(
		login,
		constant.FixtureMail,
		constant.FixturePassword,
		constant.SourceLocal,
	)
	assert.Integer(t, http.StatusBadRequest, again)
}

func TestPasskeyEnrolledThroughPage(t *testing.T) {
	o := flow_tester.New(t)
	page := o.AdministratorCookie()
	empty, before := o.PasskeysPage(page)
	assert.Integer(t, http.StatusOK, empty)
	assert.StringContains(t, "No passkeys yet.", before)
	challenge, enrolment := o.PasskeyEnrolment(page)
	status, _ := o.FinishPasskeyEnrolment(
		page,
		enrolment,
		"laptop",
		passkey_tester.New(t).Register(
			"laptop-key",
			challenge,
			o.Base().Issuer(),
		),
	)
	assert.Integer(t, http.StatusNoContent, status)
	_, after := o.PasskeysPage(page)
	assert.StringContains(t, `value="laptop"`, after)
}

func TestPasskeyEnrolmentRefusalIsPlainText(t *testing.T) {
	o := flow_tester.New(t)
	page := o.AdministratorCookie()
	_, enrolment := o.PasskeyEnrolment(page)
	status, body := o.FinishPasskeyEnrolment(
		page,
		enrolment,
		"laptop",
		[]byte("{}"),
	)
	assert.Integer(t, http.StatusBadRequest, status)
	assert.String(t, "the authenticator's answer was not accepted\n", body)
}
