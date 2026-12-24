package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/gw2/log_manager/log"
	"github.com/funtimecoding/soil/pkg/gw2/log_manager/response"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/store"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/unit/service_tester"
	"testing"
)

func TestCancelledCallerGetsErrorAndCreatesNoRaid(t *testing.T) {
	o := service_tester.New(t)
	_, e := store.New(o.Mapper()).SaveLogEntries(
		t.Context(),
		log.NewSlice(
			[]*response.Log{
				{FileName: "20261024-201500.zevtc", MapIdentifier: 38},
			},
		),
	)
	assert.NoError(t, e)
	s := o.Service()
	x, cancel := context.WithCancel(t.Context())
	cancel()
	_, f := s.Raids(x)
	assert.ErrorIs(t, f, context.Canceled)
	_, g := s.CreateRaid(x, []string{"20261024-201500.zevtc"})
	assert.ErrorIs(t, g, context.Canceled)
	raids, h := s.Raids(t.Context())
	assert.NoError(t, h)
	assert.Count(t, 0, raids)
}
