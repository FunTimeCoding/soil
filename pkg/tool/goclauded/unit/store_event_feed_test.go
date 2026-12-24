package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/store_tester"
	"testing"
)

func TestEventFeedWalksForward(t *testing.T) {
	s := store_tester.New(t)
	s.EnsureSession("session-1")

	for _, topic := range []string{"first", "second", "third"} {
		assert.NoError(
			t,
			s.Store.LogEvent(
				t.Context(),
				"session-1",
				constant.Announce,
				"Ash",
				map[string]string{constant.Topic: topic},
			),
		)
	}

	page, e := s.Store.EventFeed(t.Context(), 0, nil, 10)
	assert.NoError(t, e)
	assert.Count(t, 3, page.Records)
	assert.String(t, "first", page.Records[0].Metadata[constant.Topic])
	assert.String(t, "third", page.Records[2].Metadata[constant.Topic])
	assert.False(t, page.More)
}

func TestEventFeedRespectsCursor(t *testing.T) {
	s := store_tester.New(t)
	s.EnsureSession("session-1")

	for _, topic := range []string{"first", "second", "third"} {
		assert.NoError(
			t,
			s.Store.LogEvent(
				t.Context(),
				"session-1",
				constant.Announce,
				"Ash",
				map[string]string{constant.Topic: topic},
			),
		)
	}

	all, e := s.Store.EventFeed(t.Context(), 0, nil, 10)
	assert.NoError(t, e)
	page, e := s.Store.EventFeed(
		t.Context(),
		all.Records[0].Identifier,
		nil,
		10,
	)
	assert.NoError(t, e)
	assert.Count(t, 2, page.Records)
	assert.String(t, "second", page.Records[0].Metadata[constant.Topic])
}

func TestEventFeedFiltersKinds(t *testing.T) {
	s := store_tester.New(t)
	s.EnsureSession("session-1")
	assert.NoError(
		t,
		s.Store.LogEvent(
			t.Context(),
			"session-1",
			constant.Announce,
			"Ash",
			map[string]string{constant.Topic: "announced"},
		),
	)
	assert.NoError(
		t,
		s.Store.LogEvent(
			t.Context(),
			"session-1",
			constant.Label,
			"Ash",
			map[string]string{constant.Key: "character"},
		),
	)
	page, e := s.Store.EventFeed(t.Context(), 0, []string{constant.Label}, 10)
	assert.NoError(t, e)
	assert.Count(t, 1, page.Records)
	assert.String(t, "character", page.Records[0].Metadata[constant.Key])
}

func TestEventFeedHonoursLimit(t *testing.T) {
	s := store_tester.New(t)
	s.EnsureSession("session-1")

	for _, topic := range []string{"first", "second", "third"} {
		assert.NoError(
			t,
			s.Store.LogEvent(
				t.Context(),
				"session-1",
				constant.Announce,
				"Ash",
				map[string]string{constant.Topic: topic},
			),
		)
	}

	page, e := s.Store.EventFeed(t.Context(), 0, nil, 2)
	assert.NoError(t, e)
	assert.Count(t, 2, page.Records)
	assert.String(t, "first", page.Records[0].Metadata[constant.Topic])
	assert.Integer(t, int(page.Records[1].Identifier), int(page.Next))
	assert.True(t, page.More)
}

func TestEventFeedEmptyBeyondEnd(t *testing.T) {
	s := store_tester.New(t)
	s.EnsureSession("session-1")
	assert.NoError(
		t,
		s.Store.LogEvent(
			t.Context(),
			"session-1",
			constant.Announce,
			"Ash",
			map[string]string{constant.Topic: "only"},
		),
	)
	page, e := s.Store.EventFeed(t.Context(), 9000, nil, 10)
	assert.NoError(t, e)
	assert.Count(t, 0, page.Records)
	assert.Integer(t, 9000, int(page.Next))
}
