package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/metric_tester"
	"github.com/funtimecoding/soil/pkg/web/markup_tester"
	"net/http"
	"strings"
	"testing"
)

func TestPageListsTargetsFolded(t *testing.T) {
	s := base.New(t, base.WithMetric(metric_tester.WithOwn("bravo")))
	s.Metric.SeedDirectory()
	page := s.Served().Body(t, "/")
	m := markup_tester.New(t)
	m.AssertCount(3, page, "details.directory-target")
	m.AssertCount(0, page, "details.directory-target[open]")
	m.AssertCount(1, page, "details[open] > details.directory-target")
	m.AssertText("ours", page, "details.directory-target summary .chip")
	m.AssertUniqueIdentifiers(page)
	m.AssertClassesStyled(page)
}

func TestPageFilterOpensWhatMatches(t *testing.T) {
	s := base.New(t, base.WithMetric())
	s.Metric.SeedDirectory()
	page := s.Served().Body(t, "/?query=charlie")
	m := markup_tester.New(t)
	m.AssertCount(1, page, "details.directory-target")
	m.AssertCount(1, page, "details.directory-target[open]")
	m.AssertText("charlie", page, "td mark.highlight")
	m.AssertAttribute("charlie", page, "form.entry input[name=query]", "value")
}

func TestPageFormFollowsTyping(t *testing.T) {
	s := base.New(t, base.WithMetric())
	s.Metric.SeedDirectory()
	page := s.Served().Body(t, "/")
	m := markup_tester.New(t)
	m.AssertAttribute("true", page, "form.entry", "hx-push-url")
	m.AssertAttribute("#directory", page, "form.entry", "hx-target")
	m.AssertAttribute("alfa", page, "form.entry input[name=instance]", "value")
}

func TestPageAnswersRegionToExtendedRequest(t *testing.T) {
	s := base.New(t, base.WithMetric())
	s.Metric.SeedDirectory()
	fragment := s.Served().ExtendedBody(t, "/?query=golf")
	assert.False(t, strings.Contains(fragment, "<html"))
	assert.False(t, strings.Contains(fragment, "form"))
	assert.StringContains(t, "foxtrot", fragment)
}

func TestPagePicksBetweenSeveralInstances(t *testing.T) {
	s := base.New(
		t,
		base.WithMetric(metric_tester.WithInstances("alfa", "bravo")),
	)
	s.Metric.SeedDirectory()
	page := s.Served().Body(t, "/")
	m := markup_tester.New(t)
	m.AssertCount(2, page, "nav a.chip")
	m.AssertText("alfa", page, "nav a.chip[aria-current]")
	m.AssertAttribute(
		"/?instance=bravo",
		page,
		"nav a.chip:not([aria-current])",
		"href",
	)
}

func TestPageNoPickerForOneInstance(t *testing.T) {
	s := base.New(t, base.WithMetric())
	s.Metric.SeedDirectory()
	markup_tester.New(t).AssertCount(0, s.Served().Body(t, "/"), "nav a.chip")
}

func TestPageUnknownInstanceNotFound(t *testing.T) {
	s := base.New(t, base.WithMetric())
	assert.Integer(
		t,
		http.StatusNotFound,
		s.Served().Status(t, "/?instance=zulu"),
	)
}

func TestPageListsUnresolvedQueries(t *testing.T) {
	s := base.New(t, base.WithMetric())
	s.Client.AddModel(
		`{"uid":"papa","title":"Papa","panels":[{"title":"Quebec",
			"datasource":"$datasource","targets":[{"expr":"romeo"}]}]}`,
	)
	s.Metric.SeedDirectory()
	page := s.Served().Body(t, "/")
	assert.StringContains(t, "Unresolved dashboard queries", page)
	assert.StringContains(t, "datasource variable $datasource", page)
}

func TestPageNamesDashboardWithoutGrafanaWhenOnlyOne(t *testing.T) {
	s := base.New(t, base.WithMetric())
	s.Grafana.Reads = map[string]string{"prometheus-alfa": "alfa"}
	s.Client.AddModel(
		`{"uid":"papa","title":"Papa","panels":[{"title":"Quebec",
			"datasource":{"type":"prometheus","uid":"prometheus-alfa"},
			"targets":[{"expr":"romeo"}]}]}`,
	)
	s.Metric.SeedDirectory()
	s.Metric.Alfa().SeedSelected("romeo", "echo")
	page := s.Served().Body(t, "/?query=echo")
	markup_tester.New(t).AssertText("dash Papa", page, "td .chip")
}

func TestPageWithoutPrometheusSaysSo(t *testing.T) {
	page := base.New(t).Served().Body(t, "/")
	assert.StringContains(
		t,
		"No instance in the inventory has a Prometheus",
		page,
	)
}

func TestPageServesFavicon(t *testing.T) {
	base.New(t, base.WithMetric()).Served().VerifyFavicon(t)
}
