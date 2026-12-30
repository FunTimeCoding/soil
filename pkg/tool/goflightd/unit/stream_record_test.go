package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/relational/manual_transaction"
	"github.com/funtimecoding/soil/pkg/system/run/stream/mock_stream"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/unit/service_tester"
	"testing"
	"time"
)

func TestEventReadBeforeCancelIsStillRecorded(t *testing.T) {
	s := service_tester.New(t)
	m := mock_stream.New([]string{constant.SessionSample}, true, nil)
	s.System.Serve(m)
	held, e := manual_transaction.New(s.Mapper())
	assert.NoError(t, e)
	x, cancel := context.WithCancel(t.Context())
	done := make(chan []error, 1)
	go func() { done <- s.Service().CaptureStream(x) }()
	deadline := time.Now().Add(5 * time.Second)

	for s.Pool().Stats().WaitCount == 0 {
		if time.Now().After(deadline) {
			t.Fatal("the event was never recorded")
		}

		time.Sleep(time.Millisecond)
	}

	cancel()
	assert.NoError(t, held.Rollback())
	<-done
	count, f := s.Store.EventCount(t.Context())
	assert.NoError(t, f)
	assert.Integer(t, 1, count)
}
