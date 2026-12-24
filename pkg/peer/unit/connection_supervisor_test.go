package unit

import (
	"context"
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer/connection_supervisor"
	"github.com/funtimecoding/soil/pkg/peer/connection_supervisor/connection_adapter"
	"github.com/funtimecoding/soil/pkg/peer/outage_tracker/outage_edge"
	"github.com/funtimecoding/soil/pkg/peer/unit/supervised_peer"
	"github.com/funtimecoding/soil/pkg/web/outage_tester"
	"sync"
	"testing"
	"time"
)

func TestSupervisedConnectionReopensAfterItDrops(t *testing.T) {
	p := supervised_peer.New()
	r := memory.New()
	h := connection_supervisor.New(
		"lima",
		p,
		logger.New(context.Background()),
		r,
	).WithBackoff(
		time.Millisecond,
		4*time.Millisecond,
	)
	h.Start(t.Context())
	defer h.Close()
	assert.Signalled(t, p.Served())
	p.End(errors.New("event channel closed"))
	assert.Signalled(t, p.Served())
	assert.Integer(t, 2, p.Opens())
	assert.Integer(t, 1, p.Closes())
	assert.Count(t, 0, r.Events())
}

func TestSupervisedConnectionWaitsOutOutage(t *testing.T) {
	p := supervised_peer.New()
	p.Refuse(
		outage_tester.RefusedDial(),
		outage_tester.RefusedDial(),
		outage_tester.New(t).Unavailable(),
	)
	r := memory.New()
	h := connection_supervisor.New(
		"mike",
		p,
		logger.New(context.Background()),
		r,
	).WithBackoff(
		time.Millisecond,
		4*time.Millisecond,
	)
	h.Start(t.Context())
	defer h.Close()
	assert.Signalled(t, p.Served())
	assert.Integer(t, 4, p.Opens())
	assert.Count(t, 0, r.Events())
}

func TestSupervisedConnectionReportsRefusalOnce(t *testing.T) {
	p := supervised_peer.New()
	p.Refuse(
		errors.New("authentication invalid"),
		errors.New("authentication invalid"),
		errors.New("authentication invalid"),
	)
	r := memory.New()
	h := connection_supervisor.New(
		"november",
		p,
		logger.New(context.Background()),
		r,
	).WithBackoff(time.Millisecond, 4*time.Millisecond)
	h.Start(t.Context())
	defer h.Close()
	assert.Signalled(t, p.Served())
	assert.Integer(t, 4, p.Opens())
	assert.Count(t, 1, r.Events())
}

func TestSupervisedConnectionReportsWhereItIsTold(t *testing.T) {
	p := supervised_peer.New()
	p.Refuse(errors.New("authentication invalid"), outage_tester.RefusedDial())
	r := memory.New()
	crossed := make(chan *outage_edge.Edge, 4)
	refused := make(chan error, 4)
	h := connection_supervisor.New(
		"quebec",
		p,
		logger.New(context.Background()),
		r,
	).WithBackoff(time.Millisecond, 4*time.Millisecond).WithReport(
		func(x *outage_edge.Edge) { crossed <- x },
		func(e error) { refused <- e },
	)
	h.Start(t.Context())
	defer h.Close()
	assert.Signalled(t, p.Served())
	assert.Count(t, 1, refused)
	assert.Count(t, 2, crossed)
	assert.True(t, (<-crossed).Unreachable)
	assert.False(t, (<-crossed).Unreachable)
	assert.Count(t, 0, r.Events())
}

func TestSupervisedConnectionIsUnavailableUntilItServes(t *testing.T) {
	p := supervised_peer.New()
	p.Refuse(outage_tester.RefusedDial())
	crossed := make(chan *outage_edge.Edge, 4)
	h := connection_supervisor.New(
		"romeo",
		p,
		logger.New(context.Background()),
		memory.New(),
	).WithBackoff(time.Hour, time.Hour).WithReport(
		func(x *outage_edge.Edge) { crossed <- x },
		func(error) {},
	)
	e := h.Unavailable()
	assert.True(t, unavailable.Is(e))
	assert.StringContains(t, "not connected", e.Error())
	h.Start(t.Context())
	defer h.Close()
	assert.True(t, assert.Signalled(t, crossed).Unreachable)
	assert.StringContains(t, "romeo unreachable since", h.Unavailable().Error())
}

func TestServingSupervisorIsAvailable(t *testing.T) {
	p := supervised_peer.New()
	h := connection_supervisor.New(
		"tango",
		p,
		logger.New(context.Background()),
		memory.New(),
	)
	h.Start(t.Context())
	defer h.Close()
	assert.Signalled(t, p.Served())
	assert.NoError(t, h.Unavailable())
}

func TestAdapterHoldsThreeFunctions(t *testing.T) {
	opened := make(chan struct{}, 4)
	closed := make(chan struct{}, 4)
	end := make(chan error, 1)
	h := connection_supervisor.New(
		"sierra",
		connection_adapter.New(
			func(context.Context) error {
				opened <- struct{}{}

				return nil
			},
			func(x context.Context) error {
				select {
				case e := <-end:
					return e
				case <-x.Done():
					return nil
				}
			},
			func() { closed <- struct{}{} },
		),
		logger.New(context.Background()),
		memory.New(),
	).WithBackoff(time.Millisecond, 4*time.Millisecond)
	h.Start(t.Context())
	defer h.Close()
	assert.Signalled(t, opened)
	end <- errors.New("device disconnected")
	assert.Signalled(t, closed)
	assert.Signalled(t, opened)
}

func TestClosingHeldConnectionEndsItWithoutReopening(t *testing.T) {
	p := supervised_peer.New()
	h := connection_supervisor.New(
		"papa",
		p,
		logger.New(context.Background()),
		memory.New(),
	).WithBackoff(time.Millisecond, 4*time.Millisecond)
	h.Start(t.Context())
	assert.Signalled(t, p.Served())
	h.Close()
	assert.Signalled(t, h.Done())
	assert.Integer(t, 1, p.Opens())
	assert.Integer(t, 2, p.Closes())
}

func TestNeverStartedSupervisorCloses(t *testing.T) {
	h := connection_supervisor.New(
		"quebec",
		supervised_peer.New(),
		logger.New(context.Background()),
		memory.New(),
	)
	closed := make(chan struct{})
	go func() {
		h.Close()
		close(closed)
	}()
	assert.Signalled(t, closed)
	assert.Signalled(t, h.Done())
}

func TestClosingWaitsForServeInFlight(t *testing.T) {
	serving := make(chan struct{}, 1)
	release := make(chan struct{})
	h := connection_supervisor.New(
		"romeo",
		connection_adapter.New(
			func(context.Context) error { return nil },
			func(context.Context) error {
				serving <- struct{}{}
				<-release

				return nil
			},
			func() {},
		),
		logger.New(context.Background()),
		memory.New(),
	)
	h.Start(t.Context())
	assert.Signalled(t, serving)
	closed := make(chan struct{})
	go func() {
		h.Close()
		close(closed)
	}()

	select {
	case <-closed:
		t.Fatal("close returned with a serve in flight")
	case <-time.After(100 * time.Millisecond):
	}

	close(release)
	assert.Signalled(t, closed)
}

func TestClosingDuringOpenClosesWhatItOpened(t *testing.T) {
	opening := make(chan struct{}, 1)
	closing := make(chan struct{}, 2)
	release := make(chan struct{})
	var mutex sync.Mutex
	var reading chan struct{}
	h := connection_supervisor.New(
		"sierra",
		connection_adapter.New(
			func(context.Context) error {
				opening <- struct{}{}
				<-release
				mutex.Lock()
				reading = make(chan struct{})
				mutex.Unlock()

				return nil
			},
			func(context.Context) error {
				mutex.Lock()
				r := reading
				mutex.Unlock()
				<-r

				return nil
			},
			func() {
				mutex.Lock()
				defer mutex.Unlock()

				if reading != nil {
					close(reading)
					reading = nil
				}

				closing <- struct{}{}
			},
		),
		logger.New(context.Background()),
		memory.New(),
	)
	h.Start(t.Context())
	assert.Signalled(t, opening)
	closed := make(chan struct{})
	go func() {
		h.Close()
		close(closed)
	}()
	assert.Signalled(t, closing)
	close(release)
	assert.Signalled(t, closed)
}
