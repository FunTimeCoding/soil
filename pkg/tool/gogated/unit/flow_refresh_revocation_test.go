package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/directory/mock_client"
	"github.com/funtimecoding/soil/pkg/time/clock_tester"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/gogated/unit/directory_tester"
	"github.com/funtimecoding/soil/pkg/tool/gogated/unit/flow_tester"
	"net/http"
	"testing"
	"time"
)

func TestRefreshStopsWhenDirectoryDropsMember(t *testing.T) {
	d := mock_client.New("")
	d.AddEntry("unique-1", "member", "member@example.test", "secret", true)
	o := flow_tester.New(t, base.WithDirectory(d))
	r := o.RegisterFleet("https://localhost/callback")
	_, token := o.Authenticated(r, "member", "secret", constant.SourceDirectory)
	d.SetMember("member", false)
	status, refusal := o.RefreshAttempt(
		r.ClientIdentifier,
		r.ClientSecret,
		token.RefreshToken,
	)
	assert.Integer(t, http.StatusBadRequest, status)
	assert.String(t, "invalid_grant", refusal)
	assert.Integer(t, 0, o.ActiveRefreshTokens(r.ClientIdentifier))
}

func TestSignOutEndsRotatedRefreshToken(t *testing.T) {
	o := flow_tester.New(t)
	r := o.RegisterFleet("https://localhost/callback")
	a, token := o.Authenticated(
		r,
		constant.FixtureMail,
		constant.FixturePassword,
		constant.SourceLocal,
	)
	rotated := o.RefreshToken(
		r.ClientIdentifier,
		r.ClientSecret,
		token.RefreshToken,
	)
	o.Logout(a.AuthenticationCookie)
	status, _ := o.RefreshAttempt(
		r.ClientIdentifier,
		r.ClientSecret,
		rotated.RefreshToken,
	)
	assert.Integer(t, http.StatusBadRequest, status)
}

func TestSignOutEndsSingleSignOnRefreshToken(t *testing.T) {
	o := flow_tester.New(t)
	r := o.RegisterFleet("https://localhost/callback")
	a, _ := o.Authenticated(
		r,
		constant.FixtureMail,
		constant.FixturePassword,
		constant.SourceLocal,
	)
	token := o.ExchangeCode(
		r.ClientIdentifier,
		r.ClientSecret,
		o.ResumeAs(
			r.ClientIdentifier,
			"https://localhost/callback",
			a.AuthenticationCookie,
			"openid offline",
			nil,
		),
	)
	o.Logout(a.AuthenticationCookie)
	status, _ := o.RefreshAttempt(
		r.ClientIdentifier,
		r.ClientSecret,
		token.RefreshToken,
	)
	assert.Integer(t, http.StatusBadRequest, status)
}

func TestRefreshWaitsWhileDirectoryIsAway(t *testing.T) {
	d := mock_client.New("")
	d.AddEntry("unique-1", "member", "member@example.test", "secret", true)
	o := flow_tester.New(t, base.WithDirectory(d))
	r := o.RegisterFleet("https://localhost/callback")
	_, token := o.Authenticated(r, "member", "secret", constant.SourceDirectory)
	d.Failure = directory_tester.Unreachable()
	status, refusal := o.RefreshAttempt(
		r.ClientIdentifier,
		r.ClientSecret,
		token.RefreshToken,
	)
	assert.Integer(t, http.StatusServiceUnavailable, status)
	assert.String(t, "temporarily_unavailable", refusal)
	assert.Integer(t, 1, o.ActiveRefreshTokens(r.ClientIdentifier))
}

func TestReplayedRefreshTokenIsRefused(t *testing.T) {
	o := flow_tester.New(t)
	r := o.RegisterFleet("https://localhost/callback")
	_, token := o.Authenticated(
		r,
		constant.FixtureMail,
		constant.FixturePassword,
		constant.SourceLocal,
	)
	o.RefreshToken(r.ClientIdentifier, r.ClientSecret, token.RefreshToken)
	status, refusal := o.RefreshAttempt(
		r.ClientIdentifier,
		r.ClientSecret,
		token.RefreshToken,
	)
	assert.Integer(t, http.StatusBadRequest, status)
	assert.String(t, "invalid_grant", refusal)
	assert.Integer(t, 0, o.ActiveRefreshTokens(r.ClientIdentifier))
}

func TestRefreshStopsAfterSignOut(t *testing.T) {
	o := flow_tester.New(t)
	r := o.RegisterFleet("https://localhost/callback")
	a, token := o.Authenticated(
		r,
		constant.FixtureMail,
		constant.FixturePassword,
		constant.SourceLocal,
	)
	o.Logout(a.AuthenticationCookie)
	status, refusal := o.RefreshAttempt(
		r.ClientIdentifier,
		r.ClientSecret,
		token.RefreshToken,
	)
	assert.Integer(t, http.StatusBadRequest, status)
	assert.String(t, "invalid_grant", refusal)
}

func TestSignOutLeavesOtherSessionRefreshing(t *testing.T) {
	o := flow_tester.New(t)
	r := o.RegisterFleet("https://localhost/callback")
	laptop, _ := o.Authenticated(
		r,
		constant.FixtureMail,
		constant.FixturePassword,
		constant.SourceLocal,
	)
	_, phone := o.Authenticated(
		r,
		constant.FixtureMail,
		constant.FixturePassword,
		constant.SourceLocal,
	)
	o.Logout(laptop.AuthenticationCookie)
	refreshed := o.RefreshToken(
		r.ClientIdentifier,
		r.ClientSecret,
		phone.RefreshToken,
	)
	assert.True(t, refreshed.AccessToken != "")
}

func TestRevokingOtherSessionsKeepsCurrentRefreshing(t *testing.T) {
	o := flow_tester.New(t)
	r := o.RegisterFleet("https://localhost/callback")
	laptop, kept := o.Authenticated(
		r,
		constant.FixtureMail,
		constant.FixturePassword,
		constant.SourceLocal,
	)
	_, ended := o.Authenticated(
		r,
		constant.FixtureMail,
		constant.FixturePassword,
		constant.SourceLocal,
	)
	o.RevokeOtherSessions(laptop.AuthenticationCookie)
	status, _ := o.RefreshAttempt(
		r.ClientIdentifier,
		r.ClientSecret,
		ended.RefreshToken,
	)
	assert.Integer(t, http.StatusBadRequest, status)
	refreshed := o.RefreshToken(
		r.ClientIdentifier,
		r.ClientSecret,
		kept.RefreshToken,
	)
	assert.True(t, refreshed.AccessToken != "")
}

func TestRefreshEndsThirtyDaysAfterSignIn(t *testing.T) {
	c := clock_tester.New(time.Now())
	o := flow_tester.New(t, base.WithClock(c.Now))
	r := o.RegisterFleet("https://localhost/callback")
	_, token := o.Authenticated(
		r,
		constant.FixtureMail,
		constant.FixturePassword,
		constant.SourceLocal,
	)
	c.Advance(29 * 24 * time.Hour)
	refreshed := o.RefreshToken(
		r.ClientIdentifier,
		r.ClientSecret,
		token.RefreshToken,
	)
	c.Advance(2 * 24 * time.Hour)
	status, refusal := o.RefreshAttempt(
		r.ClientIdentifier,
		r.ClientSecret,
		refreshed.RefreshToken,
	)
	assert.Integer(t, http.StatusBadRequest, status)
	assert.String(t, "invalid_grant", refusal)
}
