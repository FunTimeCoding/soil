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

func TestClientSubscriptionDeliversParsedEvents(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	a.Announce("client topic")
	v := s.Client().Subscription(
		"consumer",
		[]string{constant.Announce},
		logger.New(context.Background()),
		memory.New(),
	)
	v.Start(t.Context())
	defer v.Close()
	e := event_tester.New(t).NextStream(v.Events())
	assert.String(t, "announce", e.Kind)
	assert.String(t, "client topic", e.Metadata[constant.Topic])
	assert.True(t, e.Identifier > 0)
}

func TestClientSubscriptionFiltersKinds(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	a.Announce("ignored topic")
	a.Client.MustCallTool(
		constant.Label,
		map[string]any{constant.Key: "colour", constant.Value: "green"},
	)
	v := s.Client().Subscription(
		"consumer",
		[]string{constant.Label},
		logger.New(context.Background()),
		memory.New(),
	)
	v.Start(t.Context())
	defer v.Close()
	e := event_tester.New(t).NextStream(v.Events())
	assert.String(t, "label", e.Kind)
	assert.String(t, "green", e.Metadata[constant.Now])
}

func TestClientSubscriptionResumesAfterClose(t *testing.T) {
	s := base.New(t)
	v := event_tester.New(t)
	a := s.NewSession()
	a.Announce("earlier topic")
	first := s.Client().Subscription(
		"consumer",
		[]string{constant.Announce},
		logger.New(context.Background()),
		memory.New(),
	)
	first.Start(t.Context())
	v.NextStream(first.Events())
	first.Close()
	a.Announce("later topic")
	second := s.Client().Subscription(
		"consumer",
		[]string{constant.Announce},
		logger.New(context.Background()),
		memory.New(),
	)
	second.Start(t.Context())
	defer second.Close()
	e := v.NextStream(second.Events())
	assert.String(t, "later topic", e.Metadata[constant.Topic])
}

func TestClientSubscriptionClosesItsChannelOnClose(t *testing.T) {
	s := base.New(t)
	v := s.Client().Subscription(
		"consumer",
		[]string{constant.Announce},
		logger.New(context.Background()),
		memory.New(),
	)
	v.Start(t.Context())
	v.Close()
	event_tester.New(t).Drain(v.Events())
}

func TestClientSubscriptionNamesItsLineBeforeStart(t *testing.T) {
	s := base.New(t)
	v := s.Client().Subscription(
		"consumer",
		[]string{constant.Announce},
		logger.New(context.Background()),
		memory.New(),
	)
	defer v.Close()
	assert.String(t, "goclauded stream", v.Peer().Name())
}

func TestClientSubscriptionReportsRefusedTokenOnce(t *testing.T) {
	s := base.New(t)
	c := client.New(
		locator.New(webConstant.Localhost).Insecure().Port(s.ContextServer.Port),
		bearer.New("bogus"),
	)
	defer c.Close()
	r := memory.New()
	v := c.Subscription(
		"consumer",
		[]string{constant.Announce},
		logger.New(context.Background()),
		r,
	)
	v.Start(t.Context())
	defer v.Close()
	r.Await(1, soil.FixtureSignalWait)
	assert.Count(t, 1, r.Events())
}
