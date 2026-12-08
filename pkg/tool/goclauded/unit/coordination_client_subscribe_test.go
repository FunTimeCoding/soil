package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/client"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/event_tester"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/bearer"
	"testing"
)

func TestClientSubscribeDeliversParsedEvents(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	a.Announce(a.Name(), "client topic")
	events, stop := s.Client().Subscribe(
		"consumer",
		[]string{constant.Announce},
		logger.New(context.Background()),
		memory.New(),
	)
	defer stop()
	e := event_tester.New(t).NextStream(events)
	assert.String(t, "announce", e.Kind)
	assert.String(t, "client topic", e.Metadata[constant.Topic])
	assert.True(t, e.Identifier > 0)
}

func TestClientSubscribeFiltersKinds(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	a.Announce(a.Name(), "ignored topic")
	a.MustCallTool(
		constant.Label,
		map[string]any{constant.Key: "colour", constant.Value: "green"},
	)
	events, stop := s.Client().Subscribe(
		"consumer",
		[]string{constant.Label},
		logger.New(context.Background()),
		memory.New(),
	)
	defer stop()
	e := event_tester.New(t).NextStream(events)
	assert.String(t, "label", e.Kind)
	assert.String(t, "green", e.Metadata[constant.Now])
}

func TestClientSubscribeResumesAfterStop(t *testing.T) {
	s := base.New(t)
	v := event_tester.New(t)
	a := s.NewSession()
	a.Announce(a.Name(), "earlier topic")
	first, stop := s.Client().Subscribe(
		"consumer",
		[]string{constant.Announce},
		logger.New(context.Background()),
		memory.New(),
	)
	v.NextStream(first)
	stop()
	a.Announce(a.Name(), "later topic")
	second, halt := s.Client().Subscribe(
		"consumer",
		[]string{constant.Announce},
		logger.New(context.Background()),
		memory.New(),
	)
	defer halt()
	e := v.NextStream(second)
	assert.String(t, "later topic", e.Metadata[constant.Topic])
}

func TestClientSubscribeClosesItsChannelOnStop(t *testing.T) {
	s := base.New(t)
	events, stop := s.Client().Subscribe(
		"consumer",
		[]string{constant.Announce},
		logger.New(context.Background()),
		memory.New(),
	)
	stop()
	event_tester.New(t).Drain(events)
}

func TestClientSubscribeReportsRefusedTokenOnce(t *testing.T) {
	s := base.New(t)
	c := client.New(
		locator.New(webConstant.Localhost).Insecure().Port(s.Port),
		bearer.New("bogus"),
	)
	defer c.Close()
	r := memory.New()
	_, stop := c.Subscribe(
		"consumer",
		[]string{constant.Announce},
		logger.New(context.Background()),
		r,
	)
	defer stop()
	r.Await(1, soil.FixtureSignalWait)
	assert.Count(t, 1, r.Events())
}
