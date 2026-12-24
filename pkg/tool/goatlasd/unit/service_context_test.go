package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/telemetry/mock_recorder"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	generatedServer "github.com/funtimecoding/soil/pkg/tool/goatlasd/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/server"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/unit/service_tester"
	"testing"
)

func TestAnnouncementIsStoredAfterHostLeft(t *testing.T) {
	v := service_tester.New(t)
	v.SeedInventory()
	x, cancel := context.WithCancel(t.Context())
	cancel()
	_, e := server.New(
		v.Service,
		memory.New(),
		mock_recorder.New(),
	).AnnouncePowerState(
		x,
		generatedServer.AnnouncePowerStateRequestObject{
			Host: "delta",
			Body: &generatedServer.AnnouncePowerStateJSONRequestBody{
				State:     generatedServer.Asleep,
				StartTime: constant.FixturePowerStateStart,
			},
		},
	)
	held, f := v.Service.PowerStates(t.Context())
	assert.NoError(t, f)
	assert.Count(t, 1, held)
	assert.String(t, "asleep", held[0].State)
	assert.NoError(t, e)
}

func TestCancelledCallerReadsNoHosts(t *testing.T) {
	v := service_tester.New(t)
	v.SeedInventory()
	_, e := v.Service.Collect(t.Context())
	assert.NoError(t, e)
	x, cancel := context.WithCancel(t.Context())
	cancel()
	hosts, f := v.Service.Hosts(x)
	assert.Nil(t, hosts)
	assert.ErrorIs(t, f, context.Canceled)
}
