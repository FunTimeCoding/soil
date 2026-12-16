package unit

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/prometheus/types/matcher"
	"github.com/funtimecoding/soil/pkg/prometheus/types/selector"
	"github.com/funtimecoding/soil/pkg/time/clock_tester"
	timeConstant "github.com/funtimecoding/soil/pkg/time/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/unresolved"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/usage"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/user"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/metric_tester"
	"testing"
)

func TestDirectoryGroupsByJobAndNamespace(t *testing.T) {
	v := metric_tester.New(t).Directory().Targets
	assert.String(t, "alfa", v[0].Job)
	assert.String(t, "bravo", v[0].Namespace)
	assert.Count(t, 3, v[0].Metrics)
	assert.String(t, "alfa", v[1].Job)
	assert.String(t, "kilo", v[1].Namespace)
	assert.Count(t, 1, v[1].Metrics)
	assert.String(t, "foxtrot", v[2].Job)
	assert.String(t, "", v[2].Namespace)
}

func TestDirectoryMetricsSortedByName(t *testing.T) {
	m := metric_tester.New(t).Directory().Targets[0].Metrics
	assert.String(t, "charlie_total", m[0].Name)
	assert.String(t, "delta_seconds_bucket", m[1].Name)
	assert.String(t, "echo", m[2].Name)
}

func TestDirectoryDescribedFromTargetMetadata(t *testing.T) {
	m := metric_tester.New(t).Directory().Targets[0].Metrics[0]
	assert.String(t, "counter", m.Type)
	assert.String(t, "Charlie help", m.Help)
}

func TestDirectoryHistogramSampleDescribedByFamily(t *testing.T) {
	m := metric_tester.New(t).Directory().Targets[0].Metrics[1]
	assert.String(t, "histogram", m.Type)
	assert.String(t, "Delta help", m.Help)
}

func TestDirectoryRemoteWrittenDescribedByName(t *testing.T) {
	m := metric_tester.New(t).Directory().Targets[2].Metrics[0]
	assert.String(t, "gauge", m.Type)
	assert.String(t, "Golf help", m.Help)
}

func TestDirectoryUndescribedMetricBlank(t *testing.T) {
	m := metric_tester.New(t).Directory().Targets[0].Metrics[2]
	assert.String(t, "", m.Type)
	assert.Count(t, 0, m.Users)
}

func TestDirectoryRulesMarkTheirMetrics(t *testing.T) {
	v := metric_tester.New(t).Directory().Targets
	charlie := v[0].Metrics[0]
	assert.Count(t, 1, charlie.Users)
	assert.String(t, "alert", charlie.Users[0].Kind)
	assert.String(t, "Hotel", charlie.Users[0].Name)
	golf := v[2].Metrics[0]
	assert.Count(t, 2, golf.Users)
	assert.String(t, "record", golf.Users[1].Kind)
	assert.String(t, "juliet", golf.Users[1].Name)
	assert.Integer(t, 1, v[0].Used())
}

func TestCachedDirectoryKeptForItsLifetime(t *testing.T) {
	c := clock_tester.New(timeConstant.ClockTesterStart)
	o := metric_tester.New(t, metric_tester.WithClock(c.Now))
	first := o.Directory()
	cached, e := o.Service().CachedDirectory(t.Context(), "alfa")
	assert.FatalOnError(t, e)
	again, f := o.Service().CachedDirectory(t.Context(), "alfa")
	assert.FatalOnError(t, f)
	assert.True(t, cached == again)
	assert.True(t, cached != first)
	c.Advance(constant.DirectoryLifetime)
	later, g := o.Service().CachedDirectory(t.Context(), "alfa")
	assert.FatalOnError(t, g)
	assert.True(t, later != cached)
}

func TestDirectoryBuiltFreshEachCall(t *testing.T) {
	o := metric_tester.New(t)
	first := o.Directory()
	second := o.Directory()
	assert.True(t, first != second)
}

func TestDirectoryMarksOwnNamespaces(t *testing.T) {
	v := metric_tester.New(t, metric_tester.WithOwn("kilo")).Directory().Targets
	assert.False(t, v[0].Own)
	assert.True(t, v[1].Own)
	assert.False(t, v[2].Own)
}

func TestDirectoryMarksFavouriteJobs(t *testing.T) {
	v := metric_tester.New(
		t,
		metric_tester.WithFavourites("foxtrot"),
	).Directory().Targets
	assert.False(t, v[0].Favourite)
	assert.True(t, v[2].Favourite)
}

func TestDirectoryDashboardsMarkTheirMetrics(t *testing.T) {
	o := metric_tester.New(t)
	o.Source.Add(usage.New("alfa", o.DashboardUser("Whiskey"), "Oscar", "papa"))
	o.Alfa().SeedSelected("papa", "echo")
	v := o.Directory().Targets
	echo := v[0].Metrics[2]
	assert.Count(t, 1, echo.Users)
	assert.String(t, "dash", echo.Users[0].Kind)
	assert.String(t, "Whiskey", echo.Users[0].Name)
	assert.String(t, "november", echo.Users[0].Instance)
	assert.Integer(t, 2, v[0].Used())
}

func TestDirectoryMarksOnlyTargetsSelectorAdmits(t *testing.T) {
	o := metric_tester.New(t)
	o.Source.Add(usage.New("alfa", o.DashboardUser("Whiskey"), "Oscar", "papa"))
	o.Source.Add(usage.New("alfa", o.DashboardUser("Yankee"), "Oscar", "romeo"))
	o.Alfa().SeedSelectors(
		"papa",
		selector.New(
			"golf",
			matcher.New(
				prometheusConstant.JobLabel,
				prometheusConstant.MatchEqual,
				"alfa",
			),
		),
	)
	o.Alfa().SeedSelectors(
		"romeo",
		selector.New(
			"golf",
			matcher.New(
				prometheusConstant.JobLabel,
				prometheusConstant.MatchRegex,
				"fox.*",
			),
		),
	)
	users := o.Directory().Targets[2].Metrics[0].Users
	assert.Count(t, 3, users)
	assert.String(t, "Yankee", users[2].Name)
}

func TestDirectoryNamespaceMatcherNarrowsTargets(t *testing.T) {
	o := metric_tester.New(t)
	o.Source.Add(usage.New("alfa", o.DashboardUser("Whiskey"), "Oscar", "papa"))
	o.Alfa().SeedSelectors(
		"papa",
		selector.New(
			"echo",
			matcher.New(
				prometheusConstant.NamespaceLabel,
				prometheusConstant.MatchEqual,
				"kilo",
			),
		),
	)
	assert.Count(t, 0, o.Directory().Targets[0].Metrics[2].Users)
}

func TestDirectoryDashboardNamedOnceAcrossPanels(t *testing.T) {
	o := metric_tester.New(t)
	u := o.DashboardUser("Whiskey")
	o.Source.Add(usage.New("alfa", u, "Oscar", "papa"))
	o.Source.Add(usage.New("alfa", u, "Quebec", "romeo"))
	o.Alfa().SeedSelected("papa", "echo")
	o.Alfa().SeedSelected("romeo", "echo")
	assert.Count(t, 1, o.Directory().Targets[0].Metrics[2].Users)
}

func TestDirectoryOneTitleFromTwoGrafanasNamedTwice(t *testing.T) {
	o := metric_tester.New(t)
	o.Source.Add(usage.New("alfa", o.DashboardUser("Whiskey"), "Oscar", "papa"))
	o.Source.Add(
		usage.New(
			"alfa",
			user.New(constant.DashboardUser, "Whiskey").WithInstance("xray"),
			"Oscar",
			"papa",
		),
	)
	o.Alfa().SeedSelected("papa", "echo")
	users := o.Directory().Targets[0].Metrics[2].Users
	assert.Count(t, 2, users)
	assert.String(t, "november", users[0].Instance)
	assert.String(t, "xray", users[1].Instance)
}

func TestDirectoryUnparsedDashboardQueryUnresolved(t *testing.T) {
	o := metric_tester.New(t)
	o.Source.Add(usage.New("alfa", o.DashboardUser("Whiskey"), "Oscar", "papa"))
	o.Source.Add(
		usage.New("alfa", o.DashboardUser("Sierra"), "Tango", "uniform"),
	)
	o.Alfa().SeedFailure("papa", errors.New("parse error"))
	o.Alfa().SeedSelected("uniform", "echo")
	v := o.Directory()
	assert.Count(t, 1, v.Unresolved)
	assert.String(t, "november", v.Unresolved[0].Instance)
	assert.String(t, "Whiskey", v.Unresolved[0].Dashboard)
	assert.String(t, "Oscar", v.Unresolved[0].Panel)
	assert.StringContains(t, "parse error", v.Unresolved[0].Reason)
	assert.Count(t, 1, v.Targets[0].Metrics[2].Users)
}

func TestDirectoryUnresolvedFromSourceKept(t *testing.T) {
	o := metric_tester.New(t)
	o.Source.AddUnresolved(
		unresolved.New(
			constant.FixtureInstance,
			"Whiskey",
			"Oscar",
			"datasource variable $ds",
		),
	)
	v := o.Directory()
	assert.Count(t, 1, v.Unresolved)
	assert.String(t, "datasource variable $ds", v.Unresolved[0].Reason)
}
