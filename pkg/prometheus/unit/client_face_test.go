package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/prometheus"
	"github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/prometheus/face"
	"github.com/funtimecoding/soil/pkg/prometheus/mock_client"
	"github.com/funtimecoding/soil/pkg/prometheus/query_result"
	"testing"
	"time"
)

func TestClientAndItsMockShareFace(t *testing.T) {
	c := prometheus.New("127.0.0.1", 0, false, "", "")
	t.Cleanup(c.Close)
	m := mock_client.New()
	faces := []face.PrometheusClient{c, m}
	assert.Count(t, 2, faces)
}

func TestMockAnswersWhatWasSeeded(t *testing.T) {
	m := mock_client.New()
	r := query_result.New(nil, nil, nil)
	m.SeedResult(constant.TargetHealth, r)
	m.SeedFloat("free", 0.25)
	result, e := m.Query(t.Context(), constant.TargetHealth, time.Now())
	assert.NoError(t, e)
	assert.True(t, result == r)
	value, f := m.QueryFloat(t.Context(), "free", time.Now())
	assert.NoError(t, f)
	assert.Float(t, 0.25, value)
}

func TestMockFailsEveryCallOnFailure(t *testing.T) {
	m := mock_client.New()
	m.SeedFloat("free", 0.25)
	m.Failure = unavailable.Format("prometheus maintenance")
	_, e := m.QueryFloat(t.Context(), "free", time.Now())
	assert.True(t, unavailable.Is(e))
	_, f := m.Query(t.Context(), constant.TargetHealth, time.Now())
	assert.True(t, unavailable.Is(f))
}
