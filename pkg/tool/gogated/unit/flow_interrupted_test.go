package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gogated/unit/flow_tester"
	"net/http"
	"net/url"
	"testing"
)

func TestInterruptedRefreshKeepsOldToken(t *testing.T) {
	o := flow_tester.New(t)
	reg := o.Register([]string{"https://localhost/callback"})
	auth := o.Authorize(reg.ClientIdentifier, "https://localhost/callback")
	tokens := o.ExchangeCode(reg.ClientIdentifier, reg.ClientSecret, auth)
	d := o.Base().Database()
	assert.NoError(
		t,
		d.Exec(
			`CREATE TRIGGER refuse_refresh BEFORE INSERT ON refresh_token
			BEGIN SELECT RAISE(ABORT, 'refused'); END`,
		).Error,
	)
	refused, _ := o.RefreshAttempt(
		reg.ClientIdentifier,
		reg.ClientSecret,
		tokens.RefreshToken,
	)
	assert.NoError(t, d.Exec("DROP TRIGGER refuse_refresh").Error)
	status, _ := o.RefreshAttempt(
		reg.ClientIdentifier,
		reg.ClientSecret,
		tokens.RefreshToken,
	)
	assert.Integer(t, http.StatusOK, status)
	assert.True(t, refused != http.StatusOK)
}

func TestInterruptedExchangeKeepsCode(t *testing.T) {
	o := flow_tester.New(t)
	reg := o.Register([]string{"https://localhost/callback"})
	auth := o.Authorize(reg.ClientIdentifier, "https://localhost/callback")
	d := o.Base().Database()
	assert.NoError(
		t,
		d.Exec(
			`CREATE TRIGGER refuse_refresh BEFORE INSERT ON refresh_token
			BEGIN SELECT RAISE(ABORT, 'refused'); END`,
		).Error,
	)
	form := url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {auth.Code},
		"redirect_uri":  {auth.RedirectLocator},
		"client_id":     {reg.ClientIdentifier},
		"client_secret": {reg.ClientSecret},
		"code_verifier": {auth.CodeVerifier},
	}
	refused := o.ExchangeCodeRaw(form)
	assert.NoError(t, d.Exec("DROP TRIGGER refuse_refresh").Error)
	status := o.ExchangeCodeRaw(form)
	assert.Integer(t, http.StatusOK, status)
	assert.True(t, refused != http.StatusOK)
}
