package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goalertlogd/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/goalertlogd/unit/base"
	"net/http"
	"testing"
)

func TestAlertsRefuseTwoSelectors(t *testing.T) {
	s := base.New(t)
	s.SeedAlerts()
	r, e := s.GeneratedClient().GetAlertsWithResponse(
		context.Background(),
		&client.GetAlertsParams{Name: new("HighMemory"), After: new(0)},
	)
	assert.FatalOnError(t, e)
	assert.Integer(t, http.StatusBadRequest, r.StatusCode())
	assert.FatalNotNil(t, r.JSON400)
	assert.StringContains(
		t,
		"exactly one of name, after or identifier",
		r.JSON400.Error,
	)
}

func TestAlertsRefuseNoSelector(t *testing.T) {
	s := base.New(t)
	r, e := s.GeneratedClient().GetAlertsWithResponse(
		context.Background(),
		&client.GetAlertsParams{},
	)
	assert.FatalOnError(t, e)
	assert.Integer(t, http.StatusBadRequest, r.StatusCode())
}
