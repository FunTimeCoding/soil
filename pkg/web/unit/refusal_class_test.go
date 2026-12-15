package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/ambiguous"
	"github.com/funtimecoding/soil/pkg/errors/classify"
	"github.com/funtimecoding/soil/pkg/errors/not_selected"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/web/refusal"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"net/http"
	"testing"
)

func TestRefusalTakesCarriedClassOverStatus(t *testing.T) {
	e := refusal.New(
		"update device",
		upstream_server.Answered(t, http.StatusBadRequest),
		[]byte(
			`{"error":"netbox holds more than one device named alfa","class":"ambiguous"}`,
		),
	)
	assert.True(t, ambiguous.Is(e))
	assert.False(t, validation.Is(e))
	assert.False(t, classify.Reportable(e))
	assert.String(
		t,
		"update device: netbox holds more than one device named alfa",
		e.Error(),
	)
}

func TestRefusalCarriesNotSelected(t *testing.T) {
	e := refusal.New(
		"list machines",
		upstream_server.Answered(t, http.StatusBadRequest),
		[]byte(`{"error":"select an instance","class":"not_selected"}`),
	)
	assert.True(t, not_selected.Is(e))
}

func TestRefusalWithoutClassFallsBackToStatus(t *testing.T) {
	e := refusal.New(
		"update device",
		upstream_server.Answered(t, http.StatusBadRequest),
		[]byte(`{"error":"status must be one of active, offline"}`),
	)
	assert.True(t, validation.Is(e))
}

func TestRefusalIgnoresClassNotCarried(t *testing.T) {
	e := refusal.New(
		"update device",
		upstream_server.Answered(t, http.StatusBadRequest),
		[]byte(`{"error":"looks harmless","class":"reported"}`),
	)
	assert.True(t, validation.Is(e))
}
