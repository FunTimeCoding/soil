package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/unit/cleaner_tester"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/unit/tab_tracker_tester"
	"testing"
)

func TestCleanerCleansClosedSiteInBackgroundTab(t *testing.T) {
	o := cleaner_tester.New(t)
	o.Closed("alfa", "https://a.example/page")
	o.Due()
	assert.Count(t, 0, o.Service().Sweep(context.Background()))
	assert.Strings(t, []string{"https://a.example/"}, o.Client.Cleared())
	assert.Integer(t, 0, o.Client.Intercepts())
	tabs, e := o.Client.Tree(t.Context())
	assert.NoError(t, e)
	assert.Count(t, 0, tabs)
}

func TestCleanerWaitsForDelay(t *testing.T) {
	o := cleaner_tester.New(t)
	o.Closed("alfa", "https://a.example/page")
	assert.Count(t, 0, o.Service().Sweep(context.Background()))
	assert.Count(t, 0, o.Client.Cleared())
}

func TestCleanerSparesKeptAndOpenSites(t *testing.T) {
	o := cleaner_tester.New(t)
	assert.NoError(t, o.Whitelist.Service().Keep(t.Context(), "kept.example"))
	o.Opened("bravo", "https://b.example/")
	o.Closed(
		"alfa",
		"https://a.example/",
		"https://www.kept.example/",
		"https://b.example/other",
	)
	o.Due()
	assert.Count(t, 0, o.Service().Sweep(context.Background()))
	assert.Strings(t, []string{"https://a.example/"}, o.Client.Cleared())
}

func TestCleanerCalledOffWhenSiteReopened(t *testing.T) {
	o := cleaner_tester.New(t)
	o.Closed("alfa", "https://a.example/")
	o.Opened("charlie", "https://a.example/again")
	o.Due()
	assert.Count(t, 0, o.Service().Sweep(context.Background()))
	assert.Count(t, 0, o.Client.Cleared())
}

func TestCleanerCleansTabClosedWithoutEvent(t *testing.T) {
	o := cleaner_tester.New(t)
	o.Tabs.Map.Observe(
		tab_tracker_tester.Load("alfa", "https://a.example/page"),
	)
	o.Opened("bravo", "https://b.example/")
	assert.Count(t, 0, o.Service().Sweep(context.Background()))
	o.Due()
	assert.Count(t, 0, o.Service().Sweep(context.Background()))
	assert.Strings(t, []string{"https://a.example/"}, o.Client.Cleared())
}

func TestCleanerVisitsProfileCookiePaths(t *testing.T) {
	o := cleaner_tester.New(t)
	o.Whitelist.Cookies(constant.FixtureCookieTable, "old.example")
	o.Whitelist.CookiePath("old.example", "/deep")
	o.Closed("alfa", "https://a.example/")
	o.Due()
	assert.Count(t, 0, o.Service().Sweep(context.Background()))
	assert.Strings(
		t,
		[]string{
			"https://a.example/",
			"https://old.example/",
			"https://old.example/deep",
		},
		o.Client.Cleared(),
	)
}

func TestCleanerAnswersBlockedRequest(t *testing.T) {
	o := cleaner_tester.New(t)
	assert.NoError(
		t,
		o.Service().AnswerBlocked(
			t.Context(),
			tab_tracker_tester.Request("cleaner", "https://a.example/", true),
		),
	)
	assert.Strings(t, []string{"r1"}, o.Client.Provided())
}
