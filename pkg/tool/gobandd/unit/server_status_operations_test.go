package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	bandConstant "github.com/funtimecoding/soil/pkg/band/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/unit/service_tester"
	"testing"
)

func TestStatusSaysWhyGracefulShutdownWouldBeRefused(t *testing.T) {
	s := base.New(t)
	s.Alfa().SetPower(bandConstant.PowerRunning, service_tester.HardStates()...)
	r, e := s.GeneratedClient().GetStatusWithResponse(
		t.Context(),
		&client.GetStatusParams{Instance: new("alfa")},
	)
	assert.FatalOnError(t, e)
	assert.Count(t, 5, r.JSON200.Operations)

	for _, o := range r.JSON200.Operations {
		if string(o.Name) != "shutdown" || o.Force {
			continue
		}

		assert.String(t, "off soft graceful", o.State)
		assert.FatalNotNil(t, o.Refusal)
		assert.StringContains(t, "not offered", *o.Refusal)
	}
}

func TestStatusLeavesAcceptedForcedShutdownWithoutRefusal(t *testing.T) {
	s := base.New(t)
	s.Alfa().SetPower(bandConstant.PowerRunning, service_tester.HardStates()...)
	r, e := s.GeneratedClient().GetStatusWithResponse(
		t.Context(),
		&client.GetStatusParams{Instance: new("alfa")},
	)
	assert.FatalOnError(t, e)

	for _, o := range r.JSON200.Operations {
		if string(o.Name) == "shutdown" && o.Force {
			assert.String(t, "off soft", o.State)
			assert.Nil(t, o.Refusal)
		}
	}
}
