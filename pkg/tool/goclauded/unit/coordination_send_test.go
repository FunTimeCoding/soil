package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/delivery_tester"
	"testing"
)

func TestSendDirectMessage(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	b := s.NewSession()
	a.Announce(constant.FixtureSenderTopic)
	b.Announce(constant.FixtureReceiverTopic)
	b.CheckLive()
	a.Client.MustCallTool(
		constant.Send,
		map[string]any{
			constant.Recipients: []string{b.Name()},
			constant.Body:       "heads up: running lint",
		},
	)
	r := b.CheckLive()
	messages := delivery_tester.ClientKindEntries(
		r.Entries,
		constant.QueueMessage,
	)
	assert.Count(t, 1, messages)
	assert.StringContains(t, a.Name(), messages[0].Body)
	assert.StringContains(t, "heads up: running lint", messages[0].Body)
}

func TestImmediateBroadcastSaysItWasQueued(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	b := s.NewSession()
	a.Announce(constant.FixtureSenderTopic)
	b.Announce(constant.FixtureReceiverTopic)
	answer := a.Client.MustCallTool(
		constant.Send,
		map[string]any{
			constant.Body:              "foxtrot",
			constant.DeliveryParameter: "immediate",
		},
	)
	assert.StringContains(t, "queued - a broadcast never wakes anyone", answer)
}

func TestRestReportsWhetherSendWokeAnyone(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	b := s.NewSession()
	a.Announce(constant.FixtureSenderTopic)
	b.Announce(constant.FixtureReceiverTopic)
	broadcast, e := a.GeneratedClient.PostSendWithResponse(
		a.Context,
		client.SendRequest{
			Callsign: a.Name(),
			Body:     "golf",
			Delivery: new(client.Immediate),
		},
	)
	assert.NoError(t, e)
	assert.False(t, broadcast.JSON200.Immediate)
	named, f := a.GeneratedClient.PostSendWithResponse(
		a.Context,
		client.SendRequest{
			Callsign: a.Name(),
			Body:     "hotel",
			Delivery: new(client.Immediate),
			To:       &[]string{b.Name()},
		},
	)
	assert.NoError(t, f)
	assert.True(t, named.JSON200.Immediate)
}

func TestRestSendPastImmediateLimitSaysItWasHeld(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	b := s.NewSession()
	a.Announce(constant.FixtureSenderTopic)
	b.Announce(constant.FixtureReceiverTopic)
	request := client.SendRequest{
		Callsign: a.Name(),
		Body:     "tango",
		Delivery: new(client.Immediate),
		To:       &[]string{b.Name()},
	}

	for range constant.ImmediateLimit {
		r, e := a.GeneratedClient.PostSendWithResponse(a.Context, request)
		assert.NoError(t, e)
		assert.True(t, r.JSON200.Immediate)
	}

	r, e := a.GeneratedClient.PostSendWithResponse(a.Context, request)
	assert.NoError(t, e)
	assert.False(t, r.JSON200.Immediate)
}

func TestBroadcastReachesAnotherSession(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	b := s.NewSession()
	a.Announce(constant.FixtureSenderTopic)
	b.Announce("listener")
	b.CheckLive()
	a.Client.MustCallTool(
		constant.Send,
		map[string]any{constant.Body: "deploying service"},
	)
	r := b.CheckLive()
	messages := delivery_tester.ClientKindEntries(
		r.Entries,
		constant.QueueMessage,
	)
	assert.Count(t, 1, messages)
	assert.StringContains(t, "deploying service", messages[0].Body)
}

func TestModelContextSendToUnknownRecipientIsNotReported(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	a.Announce(constant.FixtureSenderTopic)
	answer := a.Client.MustCallToolError(
		constant.Send,
		map[string]any{
			constant.Recipients: []string{"nobody"},
			constant.Body:       "papa",
		},
	)
	assert.StringContains(t, "callsign not found: nobody", answer)
	assert.Count(t, 0, s.Reporter.Events())
}
