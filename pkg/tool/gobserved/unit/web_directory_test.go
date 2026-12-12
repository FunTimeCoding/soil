package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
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
	page := s.Served().Body(t, constant.MetricsPath)
	m := markup_tester.New(t)
	m.AssertCount(3, page, "details.directory-target")
	m.AssertCount(0, page, "details.directory-target[open]")
	m.AssertCount(1, page, "details[open] > details.directory-target")
	m.AssertText("ours", page, "details.directory-target summary .chip")
	m.AssertUniqueIdentifiers(page)
	m.AssertClassesStyled(page)
}

func TestPageFoldedTargetCarriesNoTable(t *testing.T) {
	s := base.New(t, base.WithMetric())
	s.Metric.SeedDirectory()
	page := s.Served().Body(t, constant.MetricsPath)
	m := markup_tester.New(t)
	m.AssertCount(0, page, "details.directory-target tr")
	m.AssertAttribute(
		"/target?instance=alfa&job=foxtrot&namespace=",
		page,
		"details.directory-target:last-of-type",
		"hx-get",
	)
	m.AssertAttribute(
		"toggle once",
		page,
		"details.directory-target",
		"hx-trigger",
	)
	m.AssertAttribute(
		"find .directory-body",
		page,
		"details.directory-target",
		"hx-target",
	)
	m.AssertAttribute(
		"/metrics?instance=alfa&query=alfa",
		page,
		"details.directory-target .directory-body a",
		"href",
	)
}

func TestTargetRouteAnswersItsTable(t *testing.T) {
	s := base.New(t, base.WithMetric())
	s.Metric.SeedDirectory()
	fragment := s.Served().ExtendedBody(
		t,
		"/target?instance=alfa&job=alfa&namespace=bravo",
	)
	assert.False(t, strings.Contains(fragment, "<html"))
	m := markup_tester.New(t)
	m.AssertCount(3, fragment, "tbody tr")
	m.AssertText("alert Hotel", fragment, "td .chip")
}

func TestTargetRouteUnknownTargetNotFound(t *testing.T) {
	s := base.New(t, base.WithMetric())
	s.Metric.SeedDirectory()
	assert.Integer(
		t,
		http.StatusNotFound,
		s.Served().Status(t, "/target?instance=alfa&job=zulu&namespace="),
	)
}

func TestPageFilterOpensWhatMatches(t *testing.T) {
	s := base.New(t, base.WithMetric())
	s.Metric.SeedDirectory()
	page := s.Served().Body(t, "/metrics?query=charlie")
	m := markup_tester.New(t)
	m.AssertCount(1, page, "details.directory-target")
	m.AssertCount(1, page, "details.directory-target[open]")
	m.AssertCount(0, page, "details.directory-target[hx-get]")
	m.AssertCount(1, page, "details.directory-target tbody tr")
	m.AssertText("charlie", page, "td mark.highlight")
	m.AssertAttribute("charlie", page, "form.entry input[name=query]", "value")
}

func TestPageFormFollowsTyping(t *testing.T) {
	s := base.New(t, base.WithMetric())
	s.Metric.SeedDirectory()
	page := s.Served().Body(t, constant.MetricsPath)
	m := markup_tester.New(t)
	m.AssertAttribute("true", page, "form.entry", "hx-push-url")
	m.AssertAttribute("#directory", page, "form.entry", "hx-target")
	m.AssertAttribute("alfa", page, "form.entry input[name=instance]", "value")
}

func TestPageAnswersRegionToExtendedRequest(t *testing.T) {
	s := base.New(t, base.WithMetric())
	s.Metric.SeedDirectory()
	fragment := s.Served().ExtendedBody(t, "/metrics?query=golf")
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
	page := s.Served().Body(t, constant.MetricsPath)
	m := markup_tester.New(t)
	m.AssertCount(2, page, "nav a.chip")
	m.AssertText("alfa", page, "nav a.chip[aria-current]")
	m.AssertAttribute(
		"/metrics?instance=bravo",
		page,
		"nav a.chip:not([aria-current])",
		"href",
	)
}

func TestPageNoPickerForOneInstance(t *testing.T) {
	s := base.New(t, base.WithMetric())
	s.Metric.SeedDirectory()
	markup_tester.New(t).AssertCount(
		0,
		s.Served().Body(t, constant.MetricsPath),
		"nav a.chip",
	)
}

func TestPageUnknownInstanceNotFound(t *testing.T) {
	s := base.New(t, base.WithMetric())
	assert.Integer(
		t,
		http.StatusNotFound,
		s.Served().Status(t, "/metrics?instance=zulu"),
	)
}

func TestPageListsUnresolvedQueries(t *testing.T) {
	s := base.New(t, base.WithMetric())
	s.Client.AddModel(
		`{"uid":"papa","title":"Papa","panels":[{"title":"Quebec",
			"datasource":"$datasource","targets":[{"expr":"romeo"}]}]}`,
	)
	s.Metric.SeedDirectory()
	page := s.Served().Body(t, constant.MetricsPath)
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
	page := s.Served().Body(t, "/metrics?query=echo")
	markup_tester.New(t).AssertText("dash Papa", page, "td .chip")
}

func TestPageWithoutPrometheusSaysSo(t *testing.T) {
	page := base.New(t).Served().Body(t, constant.MetricsPath)
	assert.StringContains(
		t,
		"No instance in the inventory has a Prometheus",
		page,
	)
}

func TestPageServesFavicon(t *testing.T) {
	base.New(t, base.WithMetric()).Served().VerifyFavicon(t)
}
