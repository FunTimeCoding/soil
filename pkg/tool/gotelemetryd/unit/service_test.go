package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/relational/lite"
	"github.com/funtimecoding/soil/pkg/telemetry/record"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/migrate"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/service"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/store"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/types/query_option"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/unit/base"
	"net/http"
	"path/filepath"
	"testing"
	"time"
)

func TestDaemonClosesItsDatabaseOnce(t *testing.T) {
	d := base.New(t).Daemon()
	d.Close()
	d.Close()
}

func TestServiceRecordsItsOwnUse(t *testing.T) {
	m := lite.New(
		logger.New(t.Context()),
		filepath.Join(t.TempDir(), "gotelemetryd.db"),
	)
	defer relational.CloseMapper(m)
	migrate.AutoMigrate(m)
	v := service.New(store.New(m), time.Now, memory.New())
	e := record.NewBaseline(
		"GetSummary",
		constant.SurfaceWebService,
		"tester",
		constant.OutcomeSuccess,
	)
	e.Detail = map[string]string{"operation": "GetSummary"}
	before := time.Now().Add(-time.Second)
	v.Record(t.Context(), e)
	events, f := v.Query(t.Context(), query_option.New())
	assert.NoError(t, f)
	assert.Count(t, 1, events)
	assert.String(t, "GetSummary", events[0].Tool)
	assert.NotNil(t, events[0].Detail)
	assert.True(t, events[0].CreateTime.After(before))
}

func TestFailingStoreIsAnsweredAndReported(t *testing.T) {
	o := base.New(t)
	c := o.GeneratedClient()
	o.Daemon().Close()
	r, e := c.GetSummaryWithResponse(
		context.Background(),
		&client.GetSummaryParams{},
	)
	assert.NoError(t, e)
	assert.Integer(t, http.StatusInternalServerError, r.StatusCode())
	assert.NotNil(t, r.JSON500)
	assert.Count(t, 2, o.Reporter.Events())
}
