package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/time/clock_tester"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/gogated/unit/flow_tester"
	"net/http"
	"net/url"
	"testing"
	"time"
)

func TestMaximumAgeExceededAsksAgain(t *testing.T) {
	c := clock_tester.NewAt(time.Now())
	o := flow_tester.New(t, base.WithClock(c.Now))
	r := o.Register([]string{"https://localhost/callback"})
	first := o.Authorize(r.ClientIdentifier, "https://localhost/callback")
	c.Advance(10 * time.Minute)
	response := o.ResumeAuthorize(
		r.ClientIdentifier,
		"https://localhost/callback",
		first.AuthenticationCookie,
		url.Values{constant.MaxAgeParameter: {"300"}},
	)
	errors.PanicClose(response.Body)
	assert.Integer(t, http.StatusOK, response.StatusCode)
	assert.String(t, "", response.Header.Get("Location"))
}

func TestMaximumAgeWithinResumes(t *testing.T) {
	c := clock_tester.NewAt(time.Now())
	o := flow_tester.New(t, base.WithClock(c.Now))
	r := o.Register([]string{"https://localhost/callback"})
	first := o.Authorize(r.ClientIdentifier, "https://localhost/callback")
	c.Advance(10 * time.Minute)
	response := o.ResumeAuthorize(
		r.ClientIdentifier,
		"https://localhost/callback",
		first.AuthenticationCookie,
		url.Values{constant.MaxAgeParameter: {"3600"}},
	)
	errors.PanicClose(response.Body)
	assert.True(t, response.Header.Get("Location") != "")
}

func TestFreshPageOpensAfterSignInThroughGate(t *testing.T) {
	assert.Integer(t, http.StatusOK, flow_tester.New(t).FreshPage())
}

func TestMaximumAgeWithinIssuesIdentityToken(t *testing.T) {
	o := flow_tester.New(t)
	r := o.Register([]string{"https://localhost/callback"})
	first := o.Authorize(r.ClientIdentifier, "https://localhost/callback")
	resumed := o.ResumeAs(
		r.ClientIdentifier,
		"https://localhost/callback",
		first.AuthenticationCookie,
		"openid offline",
		url.Values{constant.MaxAgeParameter: {"3600"}},
	)
	tokens := o.ExchangeCode(r.ClientIdentifier, r.ClientSecret, resumed)
	assert.True(t, tokens.IdentityToken != "")
}
