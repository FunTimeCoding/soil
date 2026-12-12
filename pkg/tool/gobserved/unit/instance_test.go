package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/inventory"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/instance"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/instance/connection"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/instance/grafana_connection"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/instance/prometheus_connection"
	"testing"
)

func TestInstanceWithoutPartsRefused(t *testing.T) {
	e := instance.New("alfa").Validate()
	assert.FatalNotNil(t, e)
	assert.StringContains(t, "alfa", e.Error())
}

func TestInstanceWithLokiAloneAccepted(t *testing.T) {
	i := instance.New("alfa")
	i.Loki = connection.New("bravo")
	assert.FatalOnError(t, i.Validate())
}

func TestInstanceOwnedGrafanaWithoutDirectoryRefused(t *testing.T) {
	i := instance.New("alfa")
	i.Grafana = grafana_connection.New("")
	i.Grafana.Owned = true
	e := i.Validate()
	assert.FatalNotNil(t, e)
	assert.StringContains(t, "dashboard directory", e.Error())
}

func TestInstanceGuestGrafanaAccepted(t *testing.T) {
	i := instance.New("alfa")
	i.Grafana = grafana_connection.New("bravo")
	assert.FatalOnError(t, i.Validate())
}

func TestInventoryReadsUnknownInstanceRefused(t *testing.T) {
	g := instance.New("alfa")
	g.Grafana = grafana_connection.New("")
	g.Grafana.Reads = map[string]string{"bravo": "charlie"}
	e := instance.CheckReads(inventory.New[instance.Instance](*g))
	assert.FatalNotNil(t, e)
	assert.StringContains(t, "charlie", e.Error())
}

func TestInventoryReadsInstanceWithoutPrometheusRefused(t *testing.T) {
	g := instance.New("alfa")
	g.Grafana = grafana_connection.New("")
	g.Grafana.Reads = map[string]string{"bravo": "charlie"}
	a := instance.New("charlie")
	a.Alertmanager = connection.New("delta")
	e := instance.CheckReads(inventory.New[instance.Instance](*g, *a))
	assert.FatalNotNil(t, e)
	assert.StringContains(t, "no prometheus", e.Error())
}

func TestInventoryReadsPrometheusInstanceAccepted(t *testing.T) {
	g := instance.New("alfa")
	g.Grafana = grafana_connection.New("")
	g.Grafana.Reads = map[string]string{"bravo": "charlie"}
	p := instance.New("charlie")
	p.Prometheus = prometheus_connection.New("delta")
	assert.FatalOnError(
		t,
		instance.CheckReads(inventory.New[instance.Instance](*g, *p)),
	)
}

func TestInstanceReadOnlyGrafanaAccepted(t *testing.T) {
	i := instance.New("alfa")
	i.Grafana = grafana_connection.New("")
	assert.FatalOnError(t, i.Validate())
}
