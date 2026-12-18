package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/prometheus/face"
	"github.com/funtimecoding/soil/pkg/prometheus/loki"
	"github.com/funtimecoding/soil/pkg/prometheus/loki/basic"
	"github.com/funtimecoding/soil/pkg/prometheus/loki/message"
	"github.com/funtimecoding/soil/pkg/prometheus/loki/mock_client"
	"github.com/funtimecoding/soil/pkg/prometheus/unit/loki_tester"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"testing"
	"time"
)

func TestLokiClientAndItsMockShareFace(t *testing.T) {
	c := loki.New("127.0.0.1", 0, false, "", "", false)
	t.Cleanup(c.Close)
	faces := []face.LokiClient{c, mock_client.New()}
	assert.Count(t, 2, faces)
}

func TestStreamLabelsKeptWhole(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithAnswer(
			`{"status":"success","data":{"resultType":"streams","result":[{"stream":{"namespace":"alfa","source":"bravo","stream":"stdout"},"values":[["100000000000","charlie"]]}]}}`,
		),
	)
	r, e := loki_tester.New(t, s.URL).QueryRange(
		t.Context(),
		`{namespace="alfa"}`,
		time.Unix(100, 0),
		time.Unix(200, 0),
		5,
	)
	assert.FatalOnError(t, e)
	v, _ := message.NewSlice(r)
	assert.Count(t, 1, v)
	assert.String(t, "bravo", v[0].Labels["source"])
	assert.String(t, "stdout", v[0].Stream)
	assert.String(t, "charlie", v[0].Text)
}

func TestMetricQueryKeepsSample(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithAnswer(
			`{"status":"success","data":{"resultType":"vector","result":[{"metric":{"namespace":"alfa"},"value":[1700000000.5,"3"]}]}}`,
		),
	)
	r, e := loki_tester.New(t, s.URL).Query(
		t.Context(),
		`sum by (namespace) (count_over_time({namespace="alfa"}[5m]))`,
	)
	assert.FatalOnError(t, e)
	assert.String(t, "vector", r.ResultType)
	assert.String(t, "alfa", r.Result[0].Metric[constant.NamespaceLabel])
	assert.String(t, "3", r.Result[0].Value[1].(string))
}

func TestSeriesLabelsAnswerEachSet(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithAnswer(
			`{"status":"success","data":[{"namespace":"alfa"},{"namespace":"bravo"}]}`,
		),
	)
	v, e := loki_tester.New(t, s.URL).SeriesLabels(
		t.Context(),
		`{namespace=~".+"}`,
		time.Unix(100, 0),
		time.Unix(200, 0),
	)
	assert.FatalOnError(t, e)
	assert.Count(t, 2, v)
	r := s.Last()
	assert.String(t, "/loki/api/v1/series", r.URL.Path)
	assert.String(
		t,
		`{namespace=~".+"}`,
		r.URL.Query().Get(constant.LokiMatchParameter),
	)
}

func TestReachableAsksBuildInformation(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithAnswer(`{"version":"3.6.0"}`),
	)
	assert.FatalOnError(t, loki_tester.New(t, s.URL).Reachable(t.Context()))
	assert.String(t, "/loki/api/v1/status/buildinfo", s.Last().URL.Path)
}

func TestLokiWithoutCredentialsSendsNoAuthorization(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithAnswer(`{"status":"success","data":[]}`),
	)
	c := basic.New(
		locator.NewOrigin(s.URL).Base(constant.LokiBase),
		"",
		"",
		false,
	)
	t.Cleanup(c.Close)
	_, e := c.Labels(t.Context(), time.Unix(100, 0), time.Unix(200, 0))
	assert.FatalOnError(t, e)
	_, _, okay := s.Last().BasicAuth()
	assert.False(t, okay)
}
