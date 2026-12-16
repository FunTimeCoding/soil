package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/unit/whitelist_tester"
	"net/url"
	"strings"
	"testing"
)

func TestCookiePageKeepsParentDomain(t *testing.T) {
	profile := t.TempDir()
	w := whitelist_tester.New(t)
	w.SetProfile(profile)
	v := base.New(t, base.WithProfile(profile)).Served()
	w.Cookies(constant.FixtureCookieTable, "dash.gate.example")
	page := v.Body(t, constant.CookiesPath)
	assert.StringContains(t, "Keep gate.example", page)
	assert.StringContains(t, `value="gate.example"`, page)
	body := v.PostBody(
		t,
		constant.CookieKeepPath,
		url.Values{constant.DomainField: {"gate.example"}},
	)
	assert.StringContains(t, "<h1>Profile cookies</h1>", body)
	assert.StringContains(
		t,
		`<span class="badge quiet">gate.example</span>`,
		body,
	)
	assert.False(t, strings.Contains(body, "Keep gate.example"))
}

func TestCookiePageUnreadableProfileContent(t *testing.T) {
	profile := t.TempDir()
	w := whitelist_tester.New(t)
	w.SetProfile(profile)
	s := base.New(t, base.WithProfile(profile))
	v := s.Served()
	w.Cookies(constant.FixtureCookieTableWithoutDomain)
	assert.StringContains(
		t,
		"could not be read",
		v.Body(t, constant.CookiesPath),
	)
	assert.Count(t, 0, s.Reporter.Events())
}
