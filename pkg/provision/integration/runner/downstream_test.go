package runner

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/provision"
	"github.com/funtimecoding/soil/pkg/provision/client"
	"github.com/funtimecoding/soil/pkg/provision/client/mock_client"
	"github.com/funtimecoding/soil/pkg/provision/constant"
	"github.com/funtimecoding/soil/pkg/provision/mock_runner"
	"github.com/funtimecoding/soil/pkg/provision/types/host_event"
	"github.com/funtimecoding/soil/pkg/provision/types/trigger"
	"github.com/funtimecoding/soil/pkg/provision/unit/runner_tester"
	"github.com/funtimecoding/soil/pkg/telemetry/mock_recorder"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/guard"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/bearer"
	"testing"
)

func TestApplyWithChangesTriggersDownstream(t *testing.T) {
	n := mock_runner.New()
	v := model_context_server.New(
		t,
		func(g *guard.Mux) {
			provision.Mount(n, memory.New(), mock_recorder.New(), g)
		},
	)
	defer v.Close()
	c := client.New(
		locator.New(webConstant.Localhost).Port(v.Port).Insecure(),
		bearer.New(generativeConstant.ModelContextTestToken),
	)
	defer c.Close()
	s := runner_tester.New(t, runner_tester.WithDownstream(c))
	response := make(chan *trigger.Result, 1)
	s.Trigger(trigger.Request{Response: response})
	<-response
	requests := n.Requests()
	assert.Count(t, 2, requests)
	assert.Any(
		t,
		[]string{"alfa"},
		requests[1].Parameters[constant.DownstreamChanges],
	)
	assert.Any(
		t,
		[]*host_event.Event{host_event.New("bravo", "update")},
		requests[1].Parameters[constant.DownstreamHosts],
	)
	assert.Count(t, 0, s.Reporter.Events())
}

func TestDownstreamWithRunQueuedIsNotCaptured(t *testing.T) {
	c := mock_client.New(t, "alfa")
	c.Fail(c.PostTrigger, conflict.Format("run already queued"))
	s := runner_tester.New(t, runner_tester.WithDownstream(c))
	response := make(chan *trigger.Result, 1)
	s.Trigger(trigger.Request{Response: response})
	<-response
	assert.Count(t, 0, c.Triggered())
	assert.Count(t, 0, s.Reporter.Events())
}

func TestRefusedDownstreamIsCaptured(t *testing.T) {
	n := mock_runner.New()
	v := model_context_server.New(
		t,
		func(g *guard.Mux) {
			provision.Mount(n, memory.New(), mock_recorder.New(), g)
		},
	)
	defer v.Close()
	c := client.New(
		locator.New(webConstant.Localhost).Port(v.Port).Insecure(),
		bearer.New("bravo"),
	)
	defer c.Close()
	s := runner_tester.New(t, runner_tester.WithDownstream(c))
	response := make(chan *trigger.Result, 1)
	s.Trigger(trigger.Request{Response: response})
	<-response
	assert.Count(t, 0, n.Requests())
	events := s.Reporter.Events()
	assert.Count(t, 2, events)
	assert.StringContains(t, "401", events[0].Error.Error())
	assert.Any(
		t,
		[]string{"alfa"},
		events[0].Context[constant.DownstreamChanges],
	)
	assert.Any(
		t,
		[]*host_event.Event{host_event.New("bravo", "update")},
		events[0].Context[constant.DownstreamHosts],
	)
}
