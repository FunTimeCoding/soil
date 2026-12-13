package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/prometheus/loki/basic/query_result"
	"github.com/funtimecoding/soil/pkg/prometheus/loki/basic/response"
	"github.com/funtimecoding/soil/pkg/prometheus/loki/message"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/base"
	"testing"
)

func TestServedLogsRoundTrip(t *testing.T) {
	s := base.New(t, base.WithoutGrafana(), base.WithLog())
	s.Log.Alfa().Messages = []*message.Message{
		message.New(
			[]string{"100000000000", `{"msg":"alfa"}`},
			map[string]string{"container": "bravo"},
		),
		message.New(
			[]string{"200000000000", "charlie"},
			map[string]string{"container": "bravo"},
		),
	}
	v, e := s.DaemonClient().GetLogs(
		t.Context(),
		&client.GetLogsParams{Query: `{container="bravo"}`},
	)
	assert.FatalOnError(t, e)
	assert.Count(t, 2, v.Entries)
	assert.String(t, "charlie", *v.Entries[0].Line)
	assert.String(t, "bravo", v.Entries[0].Labels["container"])
	assert.Any(t, "alfa", (*v.Entries[1].Fields)["msg"])
	assert.Nil(t, v.Limited)
	assert.Strings(t, []string{`{container="bravo"}`}, s.Log.Alfa().Asked)
}

func TestServedLogsLimitDefaultsAndHeldToLokiMaximum(t *testing.T) {
	s := base.New(t, base.WithoutGrafana(), base.WithLog())
	_, e := s.DaemonClient().GetLogs(
		t.Context(),
		&client.GetLogsParams{Query: `{container="delta"}`},
	)
	assert.FatalOnError(t, e)
	_, f := s.DaemonClient().GetLogs(
		t.Context(),
		&client.GetLogsParams{Query: `{container="delta"}`, Limit: new(9000)},
	)
	assert.FatalOnError(t, f)
	assert.Integers(t, []int{100, 5000}, s.Log.Alfa().Limits)
}

func TestServedLogsSaysLimitCutAnswer(t *testing.T) {
	s := base.New(t, base.WithoutGrafana(), base.WithLog())
	s.Log.Alfa().Messages = []*message.Message{
		message.New([]string{"100000000000", "echo"}, nil),
	}
	v, e := s.DaemonClient().GetLogs(
		t.Context(),
		&client.GetLogsParams{Query: `{container="echo"}`, Limit: new(1)},
	)
	assert.FatalOnError(t, e)
	assert.True(t, *v.Limited)
}

func TestServedLogsWithoutQueryRefused(t *testing.T) {
	s := base.New(t, base.WithoutGrafana(), base.WithLog())
	_, e := s.DaemonClient().GetLogs(t.Context(), &client.GetLogsParams{})
	assert.True(t, validation.Is(e))
	assert.Count(t, 0, s.Log.Alfa().Asked)
}

func TestServedLogsInvalidStartRefused(t *testing.T) {
	s := base.New(t, base.WithoutGrafana(), base.WithLog())
	_, e := s.DaemonClient().GetLogs(
		t.Context(),
		&client.GetLogsParams{
			Query: `{container="foxtrot"}`,
			Start: new("golf"),
		},
	)
	assert.True(t, validation.Is(e))
}

func TestServedLogMetricRoundTrip(t *testing.T) {
	s := base.New(t, base.WithoutGrafana(), base.WithLog())
	r := query_result.New()
	r.ResultType = "vector"
	r.Result = []response.Result{
		{
			Metric: map[string]string{"container": "hotel"},
			Value:  []any{1700000000.0, "7"},
		},
	}
	s.Log.Alfa().Result = r
	v, e := s.DaemonClient().GetLogMetric(
		t.Context(),
		&client.GetLogMetricParams{
			Query: `count_over_time({container="hotel"}[1h])`,
		},
	)
	assert.FatalOnError(t, e)
	assert.Integer(t, 1, v.Total)
	assert.String(t, "vector", v.Type)
	assert.String(t, "7", v.Samples[0].Value)
	assert.String(t, "hotel", v.Samples[0].Labels["container"])
}

func TestServedLogsWithoutLokiNotFound(t *testing.T) {
	s := base.New(t, base.WithoutGrafana(), base.WithMetric())
	_, e := s.DaemonClient().GetLogs(
		t.Context(),
		&client.GetLogsParams{Query: `{container="india"}`},
	)
	assert.True(t, not_found.Is(e))
}

func TestServedLogsSkipInstancesWithoutLoki(t *testing.T) {
	s := base.New(t, base.WithLog())
	v, e := s.DaemonClient().GetLogs(
		t.Context(),
		&client.GetLogsParams{Query: `{container="juliett"}`},
	)
	assert.FatalOnError(t, e)
	assert.NotNil(t, v.Entries)
	assert.Strings(t, []string{`{container="juliett"}`}, s.Log.Alfa().Asked)
}
