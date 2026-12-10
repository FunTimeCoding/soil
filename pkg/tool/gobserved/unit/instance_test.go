package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/instance"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/instance/grafana_connection"
	"testing"
)

func TestInstanceWithoutPartsRefused(t *testing.T) {
	e := instance.New("alfa").Validate()
	assert.FatalNotNil(t, e)
	assert.StringContains(t, "alfa", e.Error())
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

func TestInstanceReadOnlyGrafanaAccepted(t *testing.T) {
	i := instance.New("alfa")
	i.Grafana = grafana_connection.New("")
	assert.FatalOnError(t, i.Validate())
}
