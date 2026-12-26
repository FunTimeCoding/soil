package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/observability_instance"
	"go.yaml.in/yaml/v4"
	"testing"
)

func TestInstanceConnectionReadsEndpointAndLink(t *testing.T) {
	var i observability_instance.Instance
	errors.Panic(yaml.Unmarshal([]byte(constant.FixtureInventoryEntry), &i))
	assert.String(t, "alertmanager-operated.observability", i.Alertmanager.Host)
	assert.Integer(t, 9093, i.Alertmanager.Port)
	assert.False(t, i.Alertmanager.Secure)
	assert.String(t, "a.example", i.Alertmanager.Link.Host)
	assert.True(t, i.Alertmanager.Link.Secure)
	assert.Integer(t, 9090, i.Prometheus.Port)
	assert.String(t, "", i.Prometheus.Link.Host)
}

func TestInstancePrometheusReadsOwnAndFavourites(t *testing.T) {
	var i observability_instance.Instance
	errors.Panic(yaml.Unmarshal([]byte(constant.FixtureInventoryEntry), &i))
	assert.String(t, "prometheus-operated.observability", i.Prometheus.Host)
	assert.Strings(t, []string{"tango"}, i.Prometheus.Own)
	assert.Strings(t, []string{"host", "alloy"}, i.Prometheus.Favourites)
}
