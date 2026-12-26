package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/inventory"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/observability_instance"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/observability_instance/connection"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/observability_instance/grafana_connection"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/observability_instance/prometheus_connection"
	"testing"
)

func TestInstanceWithoutPartsRefused(t *testing.T) {
	e := observability_instance.New("alfa").Validate()
	assert.FatalNotNil(t, e)
	assert.StringContains(t, "alfa", e.Error())
}

func TestInstanceWithLokiAloneAccepted(t *testing.T) {
	i := observability_instance.New("alfa")
	i.Loki = connection.New("bravo")
	assert.NoError(t, i.Validate())
}

func TestInstanceOwnedGrafanaWithoutDirectoryRefused(t *testing.T) {
	i := observability_instance.New("alfa")
	i.Grafana = grafana_connection.New("")
	i.Grafana.Owned = true
	e := i.Validate()
	assert.FatalNotNil(t, e)
	assert.StringContains(t, "dashboard directory", e.Error())
}

func TestInstanceGuestGrafanaAccepted(t *testing.T) {
	i := observability_instance.New("alfa")
	i.Grafana = grafana_connection.New("bravo")
	assert.NoError(t, i.Validate())
}

func TestInventoryReadsUnknownInstanceRefused(t *testing.T) {
	g := observability_instance.New("alfa")
	g.Grafana = grafana_connection.New("")
	g.Grafana.Reads = map[string]string{"bravo": "charlie"}
	e := observability_instance.CheckReads(
		inventory.New[observability_instance.Instance](*g),
	)
	assert.FatalNotNil(t, e)
	assert.StringContains(t, "charlie", e.Error())
}

func TestInventoryReadsInstanceWithoutPrometheusRefused(t *testing.T) {
	g := observability_instance.New("alfa")
	g.Grafana = grafana_connection.New("")
	g.Grafana.Reads = map[string]string{"bravo": "charlie"}
	a := observability_instance.New("charlie")
	a.Alertmanager = connection.New("delta")
	e := observability_instance.CheckReads(
		inventory.New[observability_instance.Instance](*g, *a),
	)
	assert.FatalNotNil(t, e)
	assert.StringContains(t, "no prometheus", e.Error())
}

func TestInventoryReadsPrometheusInstanceAccepted(t *testing.T) {
	g := observability_instance.New("alfa")
	g.Grafana = grafana_connection.New("")
	g.Grafana.Reads = map[string]string{"bravo": "charlie"}
	p := observability_instance.New("charlie")
	p.Prometheus = prometheus_connection.New("delta")
	assert.NoError(
		t,
		observability_instance.CheckReads(
			inventory.New[observability_instance.Instance](*g, *p),
		),
	)
}

func TestInstanceReadOnlyGrafanaAccepted(t *testing.T) {
	i := observability_instance.New("alfa")
	i.Grafana = grafana_connection.New("")
	assert.NoError(t, i.Validate())
}
