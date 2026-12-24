package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert"
	"github.com/funtimecoding/soil/pkg/prometheus/unit/history_tester"
	"testing"
	"time"
)

func TestCancelledObserveChangesNoRecord(t *testing.T) {
	r := history_tester.New(t)
	r.Observe("alfa", history_tester.Moment(), history_tester.Active("bravo"))
	x, cancel := context.WithCancel(t.Context())
	cancel()
	_, e := r.Recorder.Observe(
		x,
		"alfa",
		[]*alert.Alert{history_tester.Active("charlie")},
		history_tester.Moment().Add(time.Minute),
	)
	open, f := r.Store.UnresolvedFingerprints(t.Context(), "alfa")
	assert.NoError(t, f)
	assert.Strings(t, []string{"bravo"}, open)
	assert.ErrorIs(t, e, context.Canceled)
}
