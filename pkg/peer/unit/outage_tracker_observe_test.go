package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	errorsConstant "github.com/funtimecoding/soil/pkg/errors/constant"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/remediable"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/peer/outage_tracker"
	"github.com/funtimecoding/soil/pkg/peer/outage_tracker/outage_edge"
	"syscall"
	"testing"
)

func TestObserveClassifiesTransportFailure(t *testing.T) {
	r := outage_tracker.New(memory.New())
	e := r.Observe("sentry", syscall.ECONNREFUSED)
	assert.FatalNotNil(t, e)
	assert.True(t, e.Unreachable)
	assert.String(t, "connection refused", e.Reason)
	assert.Nil(t, r.Observe("sentry", syscall.ECONNREFUSED))
	up := r.Observe("sentry", nil)
	assert.FatalNotNil(t, up)
	assert.False(t, up.Unreachable)
}

func TestObserveIgnoresNonTransportErrors(t *testing.T) {
	r := outage_tracker.New(memory.New())
	assert.Nil(t, r.Observe("sentry", not_found.New("issue", "GO-1")))
	down, _ := r.Unreachable("sentry")
	assert.False(t, down)
	r.Fail("sentry", errorsConstant.Refused)
	assert.Nil(t, r.Observe("sentry", not_found.New("issue", "GO-1")))
	down, _ = r.Unreachable("sentry")
	assert.True(t, down)
}

func TestTriageHandsBackWhatIsNotOutage(t *testing.T) {
	r := outage_tracker.New(memory.New())
	down, real := r.Triage("sentry", syscall.ECONNREFUSED)
	assert.NotNil(t, down)
	assert.NoError(t, real)
	again, quiet := r.Triage("sentry", syscall.ECONNREFUSED)
	assert.Nil(t, again)
	assert.NoError(t, quiet)
	refused := not_found.New("issue", "GO-1")
	none, back := r.Triage("sentry", refused)
	assert.Nil(t, none)
	assert.True(t, back == refused)
	up, clean := r.Triage("sentry", nil)
	assert.FatalNotNil(t, up)
	assert.False(t, up.Unreachable)
	assert.NoError(t, clean)
}

func TestTriageHandsBackRemediableOverItsConnectionCause(t *testing.T) {
	r := outage_tracker.New(memory.New())
	e := remediable.Wrap(
		syscall.ECONNREFUSED,
		"wake_tab",
		"bring the tab forward",
	)
	none, back := r.Triage("sentry", e)
	assert.Nil(t, none)
	assert.True(t, back == error(e))
	down, _ := r.Unreachable("sentry")
	assert.False(t, down)
}

func TestHandleLogsOutageOnceAndEachRefusalOncePerReason(t *testing.T) {
	r := outage_tracker.New(memory.New())
	var crossed []*outage_edge.Edge
	var refused []error
	handle := func(e error) {
		r.Handle(
			"sentry",
			e,
			func(x *outage_edge.Edge) { crossed = append(crossed, x) },
			func(f error) { refused = append(refused, f) },
		)
	}
	handle(syscall.ECONNREFUSED)
	handle(syscall.ECONNREFUSED)
	handle(not_found.New("issue", "GO-1"))
	handle(not_found.New("issue", "GO-1"))
	handle(not_found.New("issue", "GO-2"))
	handle(nil)
	assert.Count(t, 2, crossed)
	assert.True(t, crossed[0].Unreachable)
	assert.False(t, crossed[1].Unreachable)
	assert.Count(t, 2, refused)
	assert.StringContains(t, "GO-1", refused[0].Error())
	assert.StringContains(t, "GO-2", refused[1].Error())
}

func TestObserveNilOnUpHostIsSilent(t *testing.T) {
	r := outage_tracker.New(memory.New())
	assert.Nil(t, r.Observe("sentry", nil))
}
