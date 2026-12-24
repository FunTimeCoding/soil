package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/base"
	"testing"
	"time"
)

func TestClientAnswersFailedUsageReadAsFailure(t *testing.T) {
	s := base.New(t)
	s.CloseDaemon()
	_, found, e := s.Client().GetUsage(t.Context())
	assert.Error(t, e)
	assert.False(t, found)
	assert.Count(t, 1, s.Reporter.Events())
}

func TestClientAnswersNoUsageAsAbsent(t *testing.T) {
	s := base.New(t)
	r, found, e := s.Client().GetUsage(t.Context())
	assert.NoError(t, e)
	assert.False(t, found)
	assert.Nil(t, r)
}

func TestClientReadsRecordedUsage(t *testing.T) {
	s := base.New(t)
	now := s.Store.Clock()()
	assert.NoError(
		t,
		s.Store.Store.SaveRateSnapshot(
			t.Context(),
			0,
			20,
			time.Time{},
			now.Add(24*time.Hour),
		),
	)
	r, found, e := s.Client().GetUsage(t.Context())
	assert.NoError(t, e)
	assert.True(t, found)
	assert.Integer(t, 20, r.SevenDayPercent)
}

func TestClientAnswersReleasedCallsignHoldAsAbsent(t *testing.T) {
	s := base.New(t, base.WithHold(constant.FixtureChannelHold))
	s.Check("session-1")
	s.Store.Advance(time.Minute)
	r, found, e := s.Client().GetChannelCallsign(
		t.Context(),
		&client.GetChannelCallsignParams{
			Session: "session-1",
			Since:   s.Store.Clock()(),
		},
	)
	assert.NoError(t, e)
	assert.False(t, found)
	assert.Nil(t, r)
}

func TestClientReturnsMatchesOfAmbiguousQuery(t *testing.T) {
	s := base.New(t)
	s.Store.EnsureSession("abc-1111")
	s.Store.EnsureSession("abc-2222")
	r, matches, e := s.Client().GetResolve(
		t.Context(),
		&client.GetResolveParams{Query: "abc"},
	)
	assert.NoError(t, e)
	assert.Nil(t, r)
	assert.Count(t, 2, matches)
}

func TestClientResolvesUniqueQuery(t *testing.T) {
	s := base.New(t)
	s.Store.EnsureSession("abc-1111")
	r, matches, e := s.Client().GetResolve(
		t.Context(),
		&client.GetResolveParams{Query: "abc"},
	)
	assert.NoError(t, e)
	assert.Count(t, 0, matches)
	assert.String(t, "abc-1111", r.Identifier)
}
