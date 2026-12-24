package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/silence"
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/overview"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/alert_tester"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/web/alert_page"
	"github.com/funtimecoding/soil/pkg/web/markup_tester"
	"github.com/funtimecoding/soil/pkg/web/web_tester"
	"github.com/prometheus/alertmanager/api/v2/models"
	"net/http"
	"net/url"
	"testing"
	"time"
)

func TestActiveCardOffersHourDayWeek(t *testing.T) {
	o := overview.New()
	o.Read = true
	o.Alerts = []*alert.Alert{
		alert.NewBasic("lima", "Quokka", prometheusConstant.WarningSeverity, ""),
	}
	body := web_tester.New(t).Render(alert_page.Active(o, time.Now()))
	m := markup_tester.New(t)
	m.AssertCount(3, body, "form[action='/alert/lima/silence']")
	m.AssertCount(1, body, "input[name='span'][value='1h0m0s']")
	m.AssertCount(1, body, "input[name='span'][value='24h0m0s']")
	m.AssertCount(1, body, "input[name='span'][value='168h0m0s']")
	assert.StringContains(t, "silence 1h", body)
	assert.StringContains(t, "silence 1d", body)
	assert.StringContains(t, "silence 1w", body)
}

func TestSuppressedCardOffersNoSilence(t *testing.T) {
	o := overview.New()
	o.Read = true
	a := alert.NewBasic("uniform", "Oscar", "", "")
	a.State = "suppressed"
	a.Raw = &models.GettableAlert{
		Status: &models.AlertStatus{SilencedBy: []string{"papa"}},
	}
	o.Alerts = []*alert.Alert{a}
	body := web_tester.New(t).Render(alert_page.Folded(o, time.Now()))
	markup_tester.New(t).AssertCount(0, body, "form")
}

func TestSilencesListAuthorEndAndMatching(t *testing.T) {
	o := overview.New()
	o.Read = true
	end := time.Date(2026, 1, 1, 11, 0, 0, 0, time.UTC)
	o.Silences = []*silence.Silence{
		{
			Identifier: "quebec",
			Rule:       "Romeo",
			Match:      `instance="sierra"`,
			Author:     "Tango",
			End:        &end,
			Matching:   2,
		},
		{Identifier: "uniform", Rule: "Victor", Author: "Whiskey"},
	}
	body := web_tester.New(t).Render(alert_page.Silences(o))
	m := markup_tester.New(t)
	m.AssertCount(1, body, "details[open] table")
	m.AssertCount(1, body, "form[action='/silence/quebec/expire']")
	assert.StringContains(t, "2 silences", body)
	assert.StringContains(t, `instance=&#34;sierra&#34;`, body)
	assert.StringContains(t, "Tango", body)
	assert.StringContains(t, "ends ~2026-01-01", body)
	assert.StringContains(t, "2 matching", body)
	assert.StringContains(t, "stale", body)
}

func TestPermanentSilencesFolded(t *testing.T) {
	o := overview.New()
	o.Read = true
	o.Silences = []*silence.Silence{
		{
			Identifier: "xray",
			Rule:       "Yankee",
			Comment:    join.Space("zulu", prometheusConstant.PermanentTag),
			Matching:   1,
		},
	}
	body := web_tester.New(t).Render(alert_page.Silences(o))
	m := markup_tester.New(t)
	m.AssertCount(0, body, "details[open]")
	m.AssertCount(1, body, "details table")
	assert.StringContains(t, "1 permanent", body)
}

func TestCardSilenceMatchesWholeAlert(t *testing.T) {
	s := base.New(t, base.WithSkipGrafana(), base.WithAlert())
	s.Alert.Alfa().Alertmanager.Add(
		alert_tester.FiringAlert(
			"alfa",
			"Bravo",
			map[string]string{
				"instance": "charlie",
				"pod":      "delta",
				"job":      "echo",
			},
		),
	)
	served := s.Read()
	status := served.PostStatus(
		t,
		"/alert/alfa/silence",
		url.Values{"span": {"24h0m0s"}},
	)
	assert.Integer(t, http.StatusOK, status)
	m := s.Alert.Alfa().Alertmanager
	assert.Strings(t, []string{"Bravo"}, m.Silenced)
	assert.String(
		t,
		`{instance="charlie",job="echo",pod="delta"}`,
		m.Narrowed[0].String(),
	)
	assert.Strings(t, []string{"from the overview"}, m.Comments)
	assert.Any(t, []time.Duration{24 * time.Hour}, m.Durations)
}

func TestCardSilenceRefusesOtherSpans(t *testing.T) {
	s := base.New(t, base.WithSkipGrafana(), base.WithAlert())
	s.Alert.Alfa().Alertmanager.Add(
		alert.NewBasic(
			"foxtrot",
			"Golf",
			prometheusConstant.WarningSeverity,
			"",
		),
	)
	served := s.Read()
	status := served.PostStatus(
		t,
		"/alert/foxtrot/silence",
		url.Values{"span": {"2h0m0s"}},
	)
	assert.Integer(t, http.StatusBadRequest, status)
	assert.Count(t, 0, s.Alert.Alfa().Alertmanager.Silenced)
}

func TestCardSilenceOfUnknownAlertNotFound(t *testing.T) {
	s := base.New(t, base.WithSkipGrafana(), base.WithAlert())
	served := s.Read()
	status := served.PostStatus(
		t,
		"/alert/hotel/silence",
		url.Values{"span": {"1h0m0s"}},
	)
	assert.Integer(t, http.StatusNotFound, status)
}

func TestExpireReachesSilencesAlertmanager(t *testing.T) {
	s := base.New(t, base.WithSkipGrafana(), base.WithAlert())
	s.Alert.Alfa().Alertmanager.Seeded = []*silence.Silence{
		alert_tester.ActiveSilence("india", "Juliett"),
	}
	served := s.Read()
	status := served.PostStatus(t, "/silence/india/expire", url.Values{})
	assert.Integer(t, http.StatusOK, status)
	assert.Strings(t, []string{"india"}, s.Alert.Alfa().Alertmanager.Deleted)
}

func TestExpireUnknownSilenceNotFound(t *testing.T) {
	s := base.New(t, base.WithSkipGrafana(), base.WithAlert())
	served := s.Read()
	status := served.PostStatus(t, "/silence/kilo/expire", url.Values{})
	assert.Integer(t, http.StatusNotFound, status)
	assert.Count(t, 0, s.Alert.Alfa().Alertmanager.Deleted)
}

func TestPageAfterSilenceShowsIt(t *testing.T) {
	s := base.New(t, base.WithSkipGrafana(), base.WithAlert())
	s.Alert.Alfa().Alertmanager.Add(
		alert_tester.FiringAlert("lima", "Quokka", nil),
	)
	served := s.Read()
	assert.StringNotContains(t, "1 silences", served.Body(t, "/"))
	body := served.PostBody(
		t,
		"/alert/lima/silence",
		url.Values{"span": {"1h0m0s"}},
	)
	assert.StringContains(t, "1 silences", body)
}

func TestPageAfterExpireDropsIt(t *testing.T) {
	s := base.New(t, base.WithSkipGrafana(), base.WithAlert())
	s.Alert.Alfa().Alertmanager.Seeded = []*silence.Silence{
		alert_tester.ActiveSilence("uniform", "Oscar"),
	}
	served := s.Read()
	assert.StringContains(t, "Oscar", served.Body(t, "/"))
	body := served.PostBody(t, "/silence/uniform/expire", url.Values{})
	assert.Strings(t, []string{"uniform"}, s.Alert.Alfa().Alertmanager.Deleted)
	assert.StringContains(t, "Nothing firing", body)
	assert.StringNotContains(t, "Oscar", body)
}
