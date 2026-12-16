package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/classify"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/client"
	goclaudedConstant "github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/unit/worker_tester"
	"github.com/funtimecoding/soil/pkg/watch/notifier"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/bearer"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"net/http"
	"testing"
)

func TestNotifierNotifyOfCancelledCallerStillDelivers(t *testing.T) {
	sink, c := worker_tester.New(t).Sink()
	n := notifier.New(
		c,
		"mattermost",
		worker_tester.New(t).RosterGuard(c, memory.New()),
	)
	x, cancel := context.WithCancel(t.Context())
	cancel()
	assert.FatalOnError(
		t,
		n.Notify(x, "kilo", "first message", goclaudedConstant.DeliveryQueued),
	)
	assert.Integer(t, 1, len(sink.All()))
}

func TestNotifierNotify(t *testing.T) {
	sink, c := worker_tester.New(t).Sink()
	r := memory.New()
	n := notifier.New(c, "mattermost", worker_tester.New(t).RosterGuard(c, r))
	assert.FatalOnError(
		t,
		n.Notify(
			t.Context(),
			"kilo",
			"first message",
			goclaudedConstant.DeliveryImmediate,
		),
	)
	received := sink.All()
	assert.Integer(t, 1, len(received))
	assert.String(t, "kilo", received[0].Callsign)
	assert.String(t, "mattermost", received[0].Source)
	assert.String(t, "first message", received[0].Body)
	assert.String(t, "immediate", string(*received[0].Delivery))
	assert.Integer(t, 0, len(r.Events()))
}

func TestNotifierNotifySkipsEmptyCallsign(t *testing.T) {
	s := upstream_server.New(t)
	c := client.New(locator.NewOrigin(s.URL), bearer.New(""))
	t.Cleanup(c.Close)
	r := memory.New()
	n := notifier.New(c, "mattermost", worker_tester.New(t).RosterGuard(c, r))
	assert.FatalOnError(
		t,
		n.Notify(
			t.Context(),
			"",
			"first message",
			goclaudedConstant.DeliveryImmediate,
		),
	)
	assert.Integer(t, 0, s.Count())
}

func TestNotifierAnswersFailureForItsCallerToReport(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithStatus(http.StatusInternalServerError),
	)
	c := client.New(locator.NewOrigin(s.URL), bearer.New(""))
	t.Cleanup(c.Close)
	r := memory.New()
	n := notifier.New(c, "mattermost", worker_tester.New(t).RosterGuard(c, r))
	e := n.Notify(
		t.Context(),
		"kilo",
		"first message",
		goclaudedConstant.DeliveryImmediate,
	)
	assert.True(t, classify.Reportable(e))
	assert.Integer(t, 0, len(r.Events()))
}

func TestNotifierDuringGoclaudedOutageUnavailableUnreported(t *testing.T) {
	s := upstream_server.New(t)
	s.Close()
	c := client.New(locator.NewOrigin(s.URL), bearer.New(""))
	t.Cleanup(c.Close)
	r := memory.New()
	n := notifier.New(c, "mattermost", worker_tester.New(t).RosterGuard(c, r))
	assert.True(
		t,
		unavailable.Is(
			n.Notify(
				t.Context(),
				"kilo",
				"first",
				goclaudedConstant.DeliveryImmediate,
			),
		),
	)
	second := n.Notify(
		t.Context(),
		"kilo",
		"second",
		goclaudedConstant.DeliveryImmediate,
	)
	assert.True(t, unavailable.Is(second))
	assert.StringContains(t, "unreachable since", second.Error())
	assert.Integer(t, 0, len(r.Events()))
}
