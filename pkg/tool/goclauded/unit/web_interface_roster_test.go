package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/web/session_page"
	"github.com/funtimecoding/soil/pkg/web/markup_tester"
	"net/url"
	"testing"
	"time"
)

func TestRosterCardCountsWhatIsQueued(t *testing.T) {
	s := base.New(t)
	r := s.Store.EnsureSession("session-1")

	for _, text := range []string{"one", "two", "three"} {
		assert.NoError(
			t,
			s.Store.Store.PushQueue(
				t.Context(),
				"session-1",
				r.Callsign,
				constant.QueueMessage,
				text,
			),
		)
	}

	assert.StringContains(
		t,
		"3 queued",
		s.ContextServer.Body(t, constant.DashboardPath),
	)
}

func TestRosterCardShowsNothingQueuedWhenNothingWaits(t *testing.T) {
	s := base.New(t)
	s.Store.EnsureSession("session-1")
	assert.StringNotContains(
		t,
		"queued",
		s.ContextServer.Body(t, constant.DashboardPath),
	)
}

func TestRosterTogglesSitInFooterOutsideLink(t *testing.T) {
	s := base.New(t)
	s.Store.EnsureSession("session-1")
	page := s.ContextServer.Body(t, constant.DashboardPath)
	action := session_page.ActionPath("session-1", constant.ToggleAction)
	markup_tester.New(t).AssertCount(
		5,
		page,
		join.Empty(`article[hx-preserve] footer form[action="`, action, `"]`),
	)
	markup_tester.New(t).AssertCount(0, page, "a form")
	markup_tester.New(t).AssertCount(0, page, `[sse-swap^="roster-"] form`)
}

func TestRosterTogglesUnlitWithoutChannelPromise(t *testing.T) {
	s := base.New(t)
	s.Store.EnsureSession("session-1")
	markup_tester.New(t).AssertCount(
		5,
		s.ContextServer.Body(t, constant.DashboardPath),
		"footer button.outline",
	)
}

func TestRosterCruiseLitByDefaultWithChannelPromise(t *testing.T) {
	s := base.New(t, base.WithChannelAlways())
	s.Store.EnsureSession("session-1")
	page := s.ContextServer.Body(t, constant.DashboardPath)
	markup_tester.New(t).AssertCount(4, page, "footer button.outline")
	markup_tester.New(t).AssertCount(
		1,
		page,
		`footer form:has(input[value="cruise"]) input[value="off"]`,
	)
}

func TestToggleLightsAllowInPlace(t *testing.T) {
	s := base.New(t)
	s.Store.EnsureSession("session-1")
	answer := s.Submit(
		session_page.ActionPath("session-1", constant.ToggleAction),
		url.Values{
			constant.ToggleField: {"curl"},
			constant.ToggleState: {constant.ToggleChecked},
		},
		true,
	)
	markup_tester.New(t).AssertCount(
		1,
		answer,
		join.Empty(
			"div#",
			session_page.Event("session-1", constant.RosterTogglesPart),
		),
	)
	markup_tester.New(t).AssertCount(4, answer, "button.outline")
	markup_tester.New(t).AssertCount(
		1,
		answer,
		`form:has(input[value="curl"]) input[value="off"]`,
	)
	values, e := s.Store.Store.GetLabel(
		t.Context(),
		"session-1",
		constant.AllowLabel,
	)
	assert.NoError(t, e)
	assert.Strings(t, []string{"curl"}, values)
}

func TestToggleRefusesUnknownWithAlert(t *testing.T) {
	s := base.New(t)
	s.Store.EnsureSession("session-1")
	answer := s.Submit(
		session_page.ActionPath("session-1", constant.ToggleAction),
		url.Values{
			constant.ToggleField: {"python3"},
			constant.ToggleState: {constant.ToggleChecked},
		},
		true,
	)
	assert.StringContains(t, "no toggle &#34;python3&#34;", answer)
	values, e := s.Store.Store.GetLabel(
		t.Context(),
		"session-1",
		constant.AllowLabel,
	)
	assert.NoError(t, e)
	assert.Count(t, 0, values)
}

func TestDetailPageEnablesCruise(t *testing.T) {
	s := base.New(t)
	s.Store.EnsureSession("session-1")
	s.Submit(
		session_page.ActionPath("session-1", constant.ToggleAction),
		url.Values{
			constant.ToggleField: {constant.CruiseToggle},
			constant.ToggleState: {constant.ToggleChecked},
		},
		false,
	)
	setting, e := s.Store.Store.CruiseSetting(t.Context(), "session-1")
	assert.NoError(t, e)
	assert.Duration(t, 15*time.Minute, *setting.Grace)
}

func TestDetailPageTurnsCruiseOff(t *testing.T) {
	s := base.New(t)
	s.Store.EnsureSession("session-1")
	s.Submit(
		session_page.ActionPath("session-1", constant.ToggleAction),
		url.Values{
			constant.ToggleField: {constant.CruiseToggle},
			constant.ToggleState: {constant.ToggleUnchecked},
		},
		false,
	)
	setting, e := s.Store.Store.CruiseSetting(t.Context(), "session-1")
	assert.NoError(t, e)
	assert.Duration(t, 0, *setting.Grace)
}

func TestToggleRefusalOnFormIsNotReported(t *testing.T) {
	s := base.New(t)
	s.Store.EnsureSession("session-1")
	s.Submit(
		session_page.ActionPath("session-1", constant.ToggleAction),
		url.Values{
			constant.ToggleField: {"python3"},
			constant.ToggleState: {constant.ToggleChecked},
		},
		false,
	)
	assert.Count(t, 0, s.Reporter.Events())
}

func TestToggleStoreFailureInPlaceIsReported(t *testing.T) {
	s := base.New(t)
	s.Store.EnsureSession("session-1")
	assert.NoError(
		t,
		s.Store.Store.Database(t.Context()).Exec("DROP TABLE event").Error,
	)
	s.Submit(
		session_page.ActionPath("session-1", constant.ToggleAction),
		url.Values{
			constant.ToggleField: {"curl"},
			constant.ToggleState: {constant.ToggleChecked},
		},
		true,
	)
	assert.Count(t, 1, s.Reporter.Events())
}
