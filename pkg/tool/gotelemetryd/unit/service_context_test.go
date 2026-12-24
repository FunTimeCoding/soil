package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/relational/lite"
	"github.com/funtimecoding/soil/pkg/telemetry/mock_recorder"
	"github.com/funtimecoding/soil/pkg/telemetry/record"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/constant"
	generatedServer "github.com/funtimecoding/soil/pkg/tool/gotelemetryd/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/migrate"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/server"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/service"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/store"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/types/query_option"
	"path/filepath"
	"testing"
	"time"
)

func TestPostedEventIsStoredAfterSenderLeft(t *testing.T) {
	m := lite.New(
		logger.New(t.Context()),
		filepath.Join(t.TempDir(), "gotelemetryd.db"),
	)
	defer relational.CloseMapper(m)
	migrate.AutoMigrate(m.WithContext(t.Context()))
	v := service.New(store.New(m), time.Now, memory.New())
	x, cancel := context.WithCancel(t.Context())
	cancel()
	_, e := server.New(v, memory.New(), mock_recorder.New()).PostEvent(
		x,
		generatedServer.PostEventRequestObject{
			Body: &generatedServer.PostEventJSONRequestBody{
				Tool:    "alfa",
				Surface: constant.SurfaceWebService,
				Actor:   "tester",
				Outcome: constant.OutcomeSuccess,
				Kind:    "call",
			},
		},
	)
	events, f := v.Query(t.Context(), query_option.New())
	assert.NoError(t, f)
	assert.Count(t, 1, events)
	assert.NoError(t, e)
}

func TestOwnUseIsRecordedAfterCallerLeft(t *testing.T) {
	m := lite.New(
		logger.New(t.Context()),
		filepath.Join(t.TempDir(), "gotelemetryd.db"),
	)
	defer relational.CloseMapper(m)
	migrate.AutoMigrate(m.WithContext(t.Context()))
	v := service.New(store.New(m), time.Now, memory.New())
	x, cancel := context.WithCancel(t.Context())
	cancel()
	v.Record(
		x,
		record.NewBaseline(
			"GetSummary",
			constant.SurfaceWebService,
			"tester",
			constant.OutcomeSuccess,
		),
	)
	events, e := v.Query(t.Context(), query_option.New())
	assert.NoError(t, e)
	assert.Count(t, 1, events)
}

func TestCancelledCallerReadsNoEvents(t *testing.T) {
	m := lite.New(
		logger.New(t.Context()),
		filepath.Join(t.TempDir(), "gotelemetryd.db"),
	)
	defer relational.CloseMapper(m)
	migrate.AutoMigrate(m.WithContext(t.Context()))
	v := service.New(store.New(m), time.Now, memory.New())
	x, cancel := context.WithCancel(t.Context())
	cancel()
	events, e := v.Query(x, query_option.New())
	assert.Nil(t, events)
	assert.ErrorIs(t, e, context.Canceled)
}
