package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/metric_tester"
	"testing"
)

func TestDirectoryGroupsByJobAndNamespace(t *testing.T) {
	v := metric_tester.New(t).Directory()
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
	m := metric_tester.New(t).Directory()[0].Metrics
	assert.String(t, "charlie_total", m[0].Name)
	assert.String(t, "delta_seconds_bucket", m[1].Name)
	assert.String(t, "echo", m[2].Name)
}

func TestDirectoryDescribedFromTargetMetadata(t *testing.T) {
	m := metric_tester.New(t).Directory()[0].Metrics[0]
	assert.String(t, "counter", m.Type)
	assert.String(t, "Charlie help", m.Help)
}

func TestDirectoryHistogramSampleDescribedByFamily(t *testing.T) {
	m := metric_tester.New(t).Directory()[0].Metrics[1]
	assert.String(t, "histogram", m.Type)
	assert.String(t, "Delta help", m.Help)
}

func TestDirectoryRemoteWrittenDescribedByName(t *testing.T) {
	m := metric_tester.New(t).Directory()[2].Metrics[0]
	assert.String(t, "gauge", m.Type)
	assert.String(t, "Golf help", m.Help)
}

func TestDirectoryUndescribedMetricBlank(t *testing.T) {
	m := metric_tester.New(t).Directory()[0].Metrics[2]
	assert.String(t, "", m.Type)
	assert.Count(t, 0, m.Users)
}

func TestDirectoryRulesMarkTheirMetrics(t *testing.T) {
	v := metric_tester.New(t).Directory()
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
