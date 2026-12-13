package unit

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gobserve/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserve/unit/command_tester"
	"github.com/funtimecoding/soil/pkg/tool/gobserve/unit/log_fixture"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"strings"
	"testing"
)

func TestLogSelectsContainer(t *testing.T) {
	o := command_tester.New(t)
	_, _, code := o.Run(constant.LogCommand, "alfa", "--instance", "bravo")
	assert.Integer(t, 0, code)
	assert.Count(t, 1, o.Observe.LogsAsked)
	p := o.Observe.LogsAsked[0]
	assert.String(t, `{container="alfa"} | json`, p.Query)
	assert.String(t, "bravo", *p.Instance)
	assert.String(t, "1h0m0s", *p.Start)
	assert.Integer(t, 10, *p.Limit)
	assert.Integer(t, 1, o.Observe.Closed)
}

func TestLogNamespaceNarrowsSelector(t *testing.T) {
	o := command_tester.New(t)
	o.Run(constant.LogCommand, "charlie", "--namespace", "delta")
	assert.String(
		t,
		`{container="charlie", namespace="delta"} | json`,
		o.Observe.LogsAsked[0].Query,
	)
}

func TestLogExclusionsBecomeStagesUnlessMessageNamed(t *testing.T) {
	o := command_tester.New(t)
	o.Log.Exclude = []string{"echo"}
	o.Run(constant.LogCommand, "foxtrot", "--route", "/golf")
	o.Run(constant.LogCommand, "foxtrot", "--message", "echo")
	assert.String(
		t,
		`{container="foxtrot"} | json | http_route="/golf" | msg!="echo"`,
		o.Observe.LogsAsked[0].Query,
	)
	assert.String(
		t,
		`{container="foxtrot"} | json | msg="echo"`,
		o.Observe.LogsAsked[1].Query,
	)
}

func TestLogLinesOldestFirstFromOneNamespaceStayBare(t *testing.T) {
	o := command_tester.New(t)
	o.Observe.Logs = map[string]client.LogResult{
		`{container="hotel"} | json`: {
			Entries: []client.LogEntry{
				log_fixture.Entry("2026-01-01T10:02:00Z", "india", "juliett"),
				log_fixture.Entry("2026-01-01T10:01:00Z", "india", "kilo"),
			},
		},
	}
	output, _, code := o.Run(constant.LogCommand, "hotel")
	assert.Integer(t, 0, code)
	assert.True(
		t,
		strings.Index(output, "kilo") < strings.Index(output, "juliett"),
	)
	assert.StringNotContains(t, "india", output)
	assert.StringNotContains(t, "--namespace", output)
}

func TestLogLinesAcrossNamespacesNamedWithNarrowing(t *testing.T) {
	o := command_tester.New(t)
	o.Observe.Logs = map[string]client.LogResult{
		`{container="lima"} | json`: {
			Entries: []client.LogEntry{
				log_fixture.Entry("2026-01-01T10:02:00Z", "mike", "november"),
				log_fixture.Entry("2026-01-01T10:01:00Z", "oscar", "papa"),
			},
		},
	}
	output, _, _ := o.Run(constant.LogCommand, "lima")
	assert.StringContains(t, "oscar", output)
	assert.StringContains(
		t,
		"from mike, oscar - narrow with --namespace",
		output,
	)
}

func TestLogBodyOnlyPrintsBodies(t *testing.T) {
	o := command_tester.New(t)
	body := log_fixture.Entry("2026-01-01T10:01:00Z", "quebec", "")
	body.Line = nil
	body.Fields = &map[string]any{webConstant.TelemetryBody: `{"romeo":1}`}
	o.Observe.Logs = map[string]client.LogResult{
		`{container="sierra"} | json`: {
			Entries: []client.LogEntry{
				body,
				log_fixture.Entry("2026-01-01T10:00:00Z", "quebec", "tango"),
			},
		},
	}
	output, _, _ := o.Run(constant.LogCommand, "sierra", "-b")
	assert.String(t, "{\"romeo\":1}\n", output)
}

func TestLogOverviewRowPerContainerAndNamespace(t *testing.T) {
	o := command_tester.New(t)
	o.Log.Containers = []string{"uniform", "victor", "whiskey"}
	o.Observe.LogMetric = client.LogMetricResult{
		Samples: []client.LogSample{
			log_fixture.Sample("victor", "zulu", "538"),
			log_fixture.Sample("uniform", "yankee", "71684"),
			log_fixture.Sample("victor", "yankee", "1"),
		},
	}
	o.Observe.Logs = map[string]client.LogResult{
		`{container="uniform", namespace="yankee"}`: {
			Entries: []client.LogEntry{
				log_fixture.Entry("2026-01-01T10:01:00Z", "yankee", "xray"),
			},
		},
	}
	output, _, code := o.Run(constant.LogCommand)
	assert.Integer(t, 0, code)
	assert.String(
		t,
		`sum by (container, namespace) (count_over_time({container=~"uniform|victor|whiskey"}[1h]))`,
		o.Observe.LogMetricAsked[0].Query,
	)
	lines := strings.Split(strings.TrimSpace(output), "\n")
	assert.Count(t, 4, lines)
	assert.StringContains(t, "71684", lines[0])
	assert.StringContains(t, "2026-01-01", lines[0])
	assert.StringContains(t, "yankee", lines[1])
	assert.StringContains(t, "zulu", lines[2])
	assert.StringContains(t, "whiskey", lines[3])
	assert.Count(t, 3, o.Observe.LogsAsked)
	assert.Integer(t, 1, *o.Observe.LogsAsked[0].Limit)
}

func TestLogRefusalExits(t *testing.T) {
	o := command_tester.New(t)
	o.Observe.Failure = errors.New("alfa refused")
	_, failure, code := o.Run(constant.LogCommand, "bravo")
	assert.Integer(t, 1, code)
	assert.StringContains(t, "alfa refused", failure)
}

func TestLogSinceWidensCountAndLatest(t *testing.T) {
	o := command_tester.New(t)
	o.Log.Containers = []string{"kilo"}
	o.Observe.LogMetric = client.LogMetricResult{
		Samples: []client.LogSample{log_fixture.Sample("kilo", "lima", "3")},
	}
	o.Run(constant.LogCommand, "--since", "3h")
	assert.String(
		t,
		`sum by (container, namespace) (count_over_time({container=~"kilo"}[3h]))`,
		o.Observe.LogMetricAsked[0].Query,
	)
	assert.String(t, "3h0m0s", *o.Observe.LogsAsked[0].Start)
}
