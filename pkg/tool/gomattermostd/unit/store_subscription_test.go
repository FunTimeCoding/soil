package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/store/subscription"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/types/subscription_query"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/unit/worker_tester"
	"testing"
	"time"
)

func TestStoreSubscriptionRoundTrip(t *testing.T) {
	s := worker_tester.New(t).Store()
	s.MustCreate(t.Context(), subscription.New("kilo", "alfa", "bravo", "papa"))
	s.MustCreate(t.Context(), subscription.New("lima", "charlie", "bravo", ""))
	own := s.MustSubscriptions(
		t.Context(),
		subscription_query.New().Callsign("kilo"),
	)
	assert.Integer(t, 1, len(own))
	assert.String(t, "alfa", own[0].RootIdentifier)
	assert.String(t, "papa", own[0].Alias)
	assert.String(t, "bravo", own[0].ChannelIdentifier)
	root := s.MustSubscriptions(
		t.Context(),
		subscription_query.New().Root("charlie"),
	)
	assert.Integer(t, 1, len(root))
	assert.String(t, "lima", root[0].Callsign)
	assert.Integer(t, 2, len(s.MustAll(t.Context())))
}

func TestStoreSubscriptionDelete(t *testing.T) {
	s := worker_tester.New(t).Store()
	s.MustCreate(t.Context(), subscription.New("kilo", "alfa", "bravo", ""))
	s.MustCreate(t.Context(), subscription.New("lima", "alfa", "bravo", ""))
	assert.Integer(t, 1, s.MustDelete(t.Context(), "kilo", "alfa"))
	remaining := s.MustSubscriptions(
		t.Context(),
		subscription_query.New().Root("alfa"),
	)
	assert.Integer(t, 1, len(remaining))
	assert.String(t, "lima", remaining[0].Callsign)
	assert.Integer(t, 0, s.MustDelete(t.Context(), "kilo", "alfa"))
}

func TestStoreSubscriptionTouchRoot(t *testing.T) {
	s := worker_tester.New(t).Store()
	s.MustCreate(t.Context(), subscription.New("kilo", "alfa", "bravo", ""))
	s.MustCreate(t.Context(), subscription.New("lima", "alfa", "bravo", ""))
	s.MustCreate(t.Context(), subscription.New("kilo", "charlie", "bravo", ""))
	stale := time.Now().Add(-9 * 24 * time.Hour)
	s.MustTouchRoot(t.Context(), "alfa", stale)

	for _, v := range s.MustSubscriptions(
		t.Context(),
		subscription_query.New().Root("alfa"),
	) {
		assert.True(t, v.LastEventTime.Before(time.Now().Add(-8*24*time.Hour)))
	}

	assert.True(
		t,
		s.MustSubscriptions(
			t.Context(),
			subscription_query.New().Root("charlie"),
		)[0].LastEventTime.After(
			time.Now().Add(-1*time.Hour),
		),
	)
}

func TestStoreSubscriptionPrune(t *testing.T) {
	s := worker_tester.New(t).Store()
	s.MustCreate(
		t.Context(),
		subscription.New("kilo", "alfa", "bravo", "romeo"),
	)
	s.MustCreate(
		t.Context(),
		subscription.New("kilo", "charlie", "bravo", "quebec"),
	)
	s.MustTouchRoot(t.Context(), "alfa", time.Now().Add(-8*24*time.Hour))
	pruned := s.MustPrune(t.Context(), time.Now().Add(-7*24*time.Hour))
	assert.Integer(t, 1, len(pruned))
	assert.String(t, "alfa", pruned[0].RootIdentifier)
	assert.String(t, "romeo", pruned[0].Alias)
	assert.String(t, "kilo", pruned[0].Callsign)
	remaining := s.MustAll(t.Context())
	assert.Integer(t, 1, len(remaining))
	assert.String(t, "charlie", remaining[0].RootIdentifier)
}

func TestStoreSubscriptionPruneEmpty(t *testing.T) {
	s := worker_tester.New(t).Store()
	s.MustCreate(t.Context(), subscription.New("kilo", "alfa", "bravo", ""))
	assert.Integer(
		t,
		0,
		len(s.MustPrune(t.Context(), time.Now().Add(-7*24*time.Hour))),
	)
	assert.Integer(t, 1, len(s.MustAll(t.Context())))
}
