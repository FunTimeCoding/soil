package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/model/event"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/model/snapshot"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/unit/service_tester"
	"net/http"
	"testing"
	"time"
)

func TestWorkerClosesTwice(t *testing.T) {
	s := service_tester.New(t)
	w := operation_clock.New(
		"alfa",
		s.Service().Prune,
		logger.New(t.Context()),
		s.Reporter,
		time.Hour,
	)
	w.Start(t.Context())
	w.Close()
	w.Close()
}

func TestBluetoothSampleRecordsOnlyChanges(t *testing.T) {
	s := service_tester.New(t)
	s.System.Answer(constant.SystemProfiler, constant.BluetoothSample)
	assert.Count(t, 0, s.Service().SampleBluetooth(t.Context()))
	assert.Count(t, 0, s.Service().SampleBluetooth(t.Context()))
	v, e := s.Service().Status(t.Context())
	assert.NoError(t, e)
	assert.Integer(t, 2, v.Snapshots)
}

func TestWirelessSampleRecordsOnlyChanges(t *testing.T) {
	s := service_tester.New(t)
	s.System.Answer(constant.Sudo, constant.WirelessSample)
	assert.True(t, s.Service().WirelessAvailable(t.Context()))
	assert.Count(t, 0, s.Service().SampleWireless(t.Context()))
	assert.Count(t, 0, s.Service().SampleWireless(t.Context()))
	v, e := s.Service().Status(t.Context())
	assert.NoError(t, e)
	assert.Integer(t, 6, v.Snapshots)
}

func TestFailedCommandIsLoggedNotReported(t *testing.T) {
	s := service_tester.New(t)
	s.System.Fail(constant.SystemProfiler, errors.Format("exit", 1))
	s.System.Fail(constant.Sudo, errors.Format("exit", 1))
	assert.False(t, s.Service().WirelessAvailable(t.Context()))
	owned := operation_clock.New(
		"alfa",
		s.Service().SampleBluetooth,
		logger.New(t.Context()),
		s.Reporter,
		time.Hour,
	)

	defer owned.Close()
	owned.Poll(t.Context())
	assert.Count(t, 0, s.Service().SampleWireless(t.Context()))
	assert.Count(t, 0, s.Reporter.Events())
}

func TestFailingStoreIsReportedByWorker(t *testing.T) {
	s := service_tester.New(t)
	s.System.Answer(constant.SystemProfiler, constant.BluetoothSample)
	s.CloseStore()
	owned := operation_clock.New(
		"alfa",
		s.Service().SampleBluetooth,
		logger.New(t.Context()),
		s.Reporter,
		time.Hour,
	)

	defer owned.Close()
	owned.Poll(t.Context())
	assert.Count(t, 1, s.Reporter.Events())
}

func TestPruneDropsWhatIsPastRetention(t *testing.T) {
	s := service_tester.New(t)
	old := time.Now().Add(-constant.Retention - time.Hour)
	assert.NoError(
		t,
		s.Store.CreateEvent(
			t.Context(),
			event.Event{Time: old, Process: "rapportd"},
		),
	)
	assert.NoError(
		t,
		s.Store.CreateEvent(
			t.Context(),
			event.Event{Time: time.Now(), Process: "sharingd"},
		),
	)
	assert.NoError(
		t,
		s.Store.CreateSnapshot(
			t.Context(),
			snapshot.Snapshot{Time: old, Kind: "wireless"},
		),
	)
	assert.Count(t, 0, s.Service().Prune(t.Context()))
	v, e := s.Service().Status(t.Context())
	assert.NoError(t, e)
	assert.Integer(t, 1, v.Events)
	assert.Integer(t, 0, v.Snapshots)
}

func TestFailingStoreIsAnsweredAndReported(t *testing.T) {
	s := base.New(t)
	assert.NoError(t, s.Mapper().Migrator().DropTable(event.Stub()))
	r, e := s.GeneratedClient().GetStatusWithResponse(t.Context())
	assert.NoError(t, e)
	assert.Integer(t, http.StatusInternalServerError, r.StatusCode())
	assert.NotNil(t, r.JSON500)
	assert.Count(t, 1, s.Reporter.Events())
}

func TestMarkWithoutLabelIsRefused(t *testing.T) {
	s := base.New(t)
	r, e := s.GeneratedClient().PostMarkWithResponse(
		t.Context(),
		client.PostMarkJSONRequestBody{},
	)
	assert.NoError(t, e)
	assert.Integer(t, http.StatusBadRequest, r.StatusCode())
	assert.String(t, "label is required", r.JSON400.Error)
	assert.Count(t, 0, s.Reporter.Events())
}
