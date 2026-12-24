package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/classify"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/unit/whitelist_tester"
	"testing"
)

func TestWhitelistKeepsNormalizedDomains(t *testing.T) {
	s := whitelist_tester.New(t).Service()
	assert.NoError(t, s.Keep(t.Context(), " .Gate.Example "))
	assert.NoError(t, s.Keep(t.Context(), "alfa.example"))
	entries, e := s.Entries(t.Context())
	assert.NoError(t, e)
	assert.Count(t, 2, entries)
	assert.String(t, "alfa.example", entries[0].Domain)
	assert.String(t, "gate.example", entries[1].Domain)
}

func TestWhitelistDomainTwiceConflict(t *testing.T) {
	s := whitelist_tester.New(t).Service()
	assert.NoError(t, s.Keep(t.Context(), "gate.example"))
	assert.True(t, conflict.Is(s.Keep(t.Context(), "GATE.example")))
}

func TestWhitelistNonDomainValidation(t *testing.T) {
	s := whitelist_tester.New(t).Service()

	for _, v := range []string{
		"",
		"https://gate.example",
		"gate.example/path",
		"gate.example:443",
		"user@gate.example",
		"gate example",
	} {
		assert.True(t, validation.Is(s.Keep(t.Context(), v)))
	}

	entries, e := s.Entries(t.Context())
	assert.NoError(t, e)
	assert.Count(t, 0, entries)
}

func TestCleanProfileKeepsWhitelistedDomains(t *testing.T) {
	o := whitelist_tester.New(t)
	o.Cookies(
		constant.FixtureCookieTable,
		"gate.example",
		"dash.gate.example",
		"notgate.example",
		"example",
		"tracker.test",
	)
	assert.NoError(t, o.Service().Keep(t.Context(), "gate.example"))
	removed, e := o.Service().CleanProfile(t.Context())
	assert.NoError(t, e)
	assert.Integer(t, 3, int(removed))
	assert.Strings(
		t,
		[]string{"dash.gate.example", "gate.example"},
		o.Remaining(),
	)
}

func TestCleanProfileWithoutDatabaseNothing(t *testing.T) {
	removed, e := whitelist_tester.New(t).Service().CleanProfile(t.Context())
	assert.NoError(t, e)
	assert.Integer(t, 0, int(removed))
}

func TestCleanProfileUnknownSchemaReported(t *testing.T) {
	o := whitelist_tester.New(t)
	o.Cookies(constant.FixtureCookieHostTable)
	_, e := o.Service().CleanProfile(t.Context())
	assert.Error(t, e)
	assert.True(t, classify.Reportable(e))
}

func TestProfileDomainsCountedWithKeepingEntry(t *testing.T) {
	o := whitelist_tester.New(t)
	o.Cookies(
		constant.FixtureCookieTable,
		"tracker.test",
		"gate.example",
		"dash.gate.example",
	)
	o.CookiePath("tracker.test", "/deep")
	assert.NoError(t, o.Service().Keep(t.Context(), "gate.example"))
	assert.Strings(
		t,
		[]string{
			"dash.gate.example|gate.example|1|gate.example",
			"gate.example|gate.example|1|gate.example",
			"tracker.test|tracker.test|2|",
		},
		o.Domains(),
	)
}

func TestProfileDomainsParentFromPublicSuffix(t *testing.T) {
	o := whitelist_tester.New(t)
	o.Cookies(
		constant.FixtureCookieTable,
		"cdn.www.shop.co.uk",
		"localhost",
		"127.0.0.1",
	)
	assert.Strings(
		t,
		[]string{
			"127.0.0.1|127.0.0.1|1|",
			"localhost|localhost|1|",
			"cdn.www.shop.co.uk|shop.co.uk|1|",
		},
		o.Domains(),
	)
}

func TestWhitelistChangesNotified(t *testing.T) {
	o := whitelist_tester.New(t)
	assert.NoError(t, o.Service().Keep(t.Context(), "gate.example"))
	assert.Integer(t, 1, o.Notifier.Notified)
	assert.Error(t, o.Service().Keep(t.Context(), "https://gate.example"))
	assert.Error(t, o.Service().Release(t.Context(), "other.example"))
	assert.Integer(t, 1, o.Notifier.Notified)
	assert.NoError(t, o.Service().Release(t.Context(), "gate.example"))
	assert.Integer(t, 2, o.Notifier.Notified)
}

func TestWhitelistWatchNotifiesOnProfileChange(t *testing.T) {
	o := whitelist_tester.New(t)
	o.Cookies(constant.FixtureCookieTable, "tracker.test")
	assert.Count(t, 0, o.Service().Watch(t.Context()))
	assert.Integer(t, 1, o.Notifier.Notified)
	assert.Count(t, 0, o.Service().Watch(t.Context()))
	assert.Integer(t, 1, o.Notifier.Notified)
	o.CookiePath("tracker.test", "/deep")
	assert.Count(t, 0, o.Service().Watch(t.Context()))
	assert.Integer(t, 2, o.Notifier.Notified)
}

func TestWhitelistWatchFailureReportedOnce(t *testing.T) {
	o := whitelist_tester.New(t)
	o.Cookies(constant.FixtureCookieHostTable)
	assert.Count(t, 1, o.Service().Watch(t.Context()))
	assert.Count(t, 0, o.Service().Watch(t.Context()))
	o.Cookies(constant.FixtureCookieTable, "tracker.test")
	assert.Count(t, 0, o.Service().Watch(t.Context()))
	o.Cookies(constant.FixtureCookieHostTable)
	assert.Count(t, 1, o.Service().Watch(t.Context()))
}

func TestProfileDomainsWithoutDatabaseEmpty(t *testing.T) {
	assert.Strings(t, []string{}, whitelist_tester.New(t).Domains())
}

func TestWhitelistReleaseRemovesEntry(t *testing.T) {
	s := whitelist_tester.New(t).Service()
	assert.NoError(t, s.Keep(t.Context(), "gate.example"))
	assert.NoError(t, s.Release(t.Context(), "Gate.Example"))
	entries, e := s.Entries(t.Context())
	assert.NoError(t, e)
	assert.Count(t, 0, entries)
	assert.True(t, not_found.Is(s.Release(t.Context(), "gate.example")))
}
