package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/base"
	"testing"
)

func TestRestSendWithoutDeliveryWakesNamedSession(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	b := s.NewSession()
	a.Announce(constant.FixtureSenderTopic)
	b.Announce(constant.FixtureReceiverTopic)
	r, e := a.GeneratedClient.PostSendWithResponse(
		a.Context,
		client.SendRequest{
			Callsign: a.Name(),
			Body:     "kilo",
			To:       &[]string{b.Name()},
		},
	)
	assert.NoError(t, e)
	assert.True(t, r.JSON200.Immediate)
}

func TestRestNotifyWithoutDeliveryStaysQueued(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	a.Announce("working")
	a.CheckLive()
	r, e := a.GeneratedClient.PostNotifyWithResponse(
		a.Context,
		client.NotifyRequest{
			Callsign: a.Name(),
			Source:   "mattermost",
			Body:     "lima",
		},
	)
	assert.NoError(t, e)
	assert.False(t, r.JSON200.Immediate)
}

func TestRestPulseWithoutDeliveryStaysQueued(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	a.Announce("working")
	a.CheckLive()
	r, e := a.GeneratedClient.PostSessionPulseWithResponse(
		a.Context,
		a.UUID,
		client.PulseRequest{Body: "mike"},
	)
	assert.NoError(t, e)
	assert.False(t, r.JSON200.Immediate)
}

func TestModelContextSendWithoutDeliveryWakesNamedSession(t *testing.T) {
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
			constant.Body:       "november",
		},
	)
	r, e := b.GeneratedClient.GetChannelWithResponse(
		b.Context,
		&client.GetChannelParams{Callsign: b.Name()},
	)
	assert.NoError(t, e)
	assert.Count(t, 1, r.JSON200.Entries)
}

func TestModelContextBroadcastWithoutDeliverySaysItWasQueued(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	b := s.NewSession()
	a.Announce(constant.FixtureSenderTopic)
	b.Announce(constant.FixtureReceiverTopic)
	answer := a.Client.MustCallTool(
		constant.Send,
		map[string]any{constant.Body: "oscar"},
	)
	assert.StringContains(t, "queued - a broadcast never wakes anyone", answer)
}

func TestModelContextSendRefusesCruise(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	b := s.NewSession()
	a.Announce(constant.FixtureSenderTopic)
	b.Announce(constant.FixtureReceiverTopic)
	answer := a.Client.MustCallToolError(
		constant.Send,
		map[string]any{
			constant.Recipients:        []string{b.Name()},
			constant.Body:              "papa",
			constant.DeliveryParameter: "cruise",
		},
	)
	assert.StringContains(
		t,
		"value must be one of 'immediate', 'queued'",
		answer,
	)
}

func TestDeliveryDescriptionWithoutChannelPromise(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	assert.StringContains(
		t,
		"immediate (default) wakes each named recipient now; one without a channel gets it with their next prompt.",
		a.SendToolNotation(),
	)
}

func TestDeliveryDescriptionUnderChannelPromise(t *testing.T) {
	s := base.New(t, base.WithChannelAlways())
	a := s.NewSession()
	tool := a.SendToolNotation()
	assert.StringContains(
		t,
		"immediate (default) wakes each named recipient now. queued arrives",
		tool,
	)
	assert.StringNotContains(t, "without a channel", tool)
}
