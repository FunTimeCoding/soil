package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/maps"
	"github.com/funtimecoding/soil/pkg/prometheus"
	"github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/prometheus/parse"
	"time"
)

func Query(x context.Context) {
	c := prometheus.NewEnvironment()
	defer c.Close()
	t := time.Now()
	healthy := c.MustQueryIntegers(x, constant.TargetHealth, t)

	for _, k := range maps.StringKeys(healthy) {
		console.Format("Up: %s\n", k)
	}

	scrapeJobCounts := c.MustQueryIntegers(
		x,
		`count by (job)({__name__=~".+"})`,
		t,
	)

	for _, k := range maps.StringKeys(scrapeJobCounts) {
		console.Format("Scrape Job: %s Count: %d\n", k, scrapeJobCounts[k])
	}

	metricCardinalities := c.MustQueryIntegers(
		x,
		`count by (__name__)({__name__=~".+"})`,
		t,
	)

	for _, k := range maps.StringKeys(metricCardinalities) {
		console.Format("Metric: %s Count: %d\n", k, metricCardinalities[k])
	}

	console.Format(
		"Load: %.1f %.1f %.1f\n",
		c.MustQueryFloat(x, constant.Load1, t),
		c.MustQueryFloat(x, constant.Load5, t),
		c.MustQueryFloat(x, constant.Load15, t),
	)

	for _, r := range parse.Generic(c.MustQuery(x, constant.Load1, t).Value) {
		console.Format("  %s %s %s\n", r.Metric, r.Time, r.Value)
	}
}
