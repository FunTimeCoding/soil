package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/types/record_query"
	"github.com/funtimecoding/soil/pkg/prometheus/unit/history_tester"
	"testing"
)

func TestFeedWalksForwardInIdentifierOrder(t *testing.T) {
	h := history_tester.New(t)
	s := h.Store
	h.Create(3)
	first, e := s.Feed(t.Context(), 0, 2)
	assert.NoError(t, e)
	assert.Count(t, 2, first.Records)
	assert.Integer(t, 1, int(first.Records[0].Identifier))
	assert.Integer(t, 2, int(first.Records[1].Identifier))
	assert.Integer(t, 2, int(first.Next))
	assert.True(t, first.More)
	rest, f := s.Feed(t.Context(), first.Next, 2)
	assert.NoError(t, f)
	assert.Count(t, 1, rest.Records)
	assert.Integer(t, 3, int(rest.Next))
	assert.False(t, rest.More)
	done, g := s.Feed(t.Context(), rest.Next, 2)
	assert.NoError(t, g)
	assert.Count(t, 0, done.Records)
	assert.Integer(t, 3, int(done.Next))
	assert.False(t, done.More)
}

func TestByIdentifiersSkipsUnknownOnes(t *testing.T) {
	h := history_tester.New(t)
	s := h.Store
	h.Create(3)
	result, e := s.Records(
		t.Context(),
		record_query.New().Identifiers([]uint{3, 1, 99}),
	)
	assert.NoError(t, e)
	assert.Count(t, 2, result)
	assert.Integer(t, 1, int(result[0].Identifier))
	assert.Integer(t, 3, int(result[1].Identifier))
}

func TestLatestIdentifierIsHead(t *testing.T) {
	h := history_tester.New(t)
	s := h.Store
	empty, e := s.LatestIdentifier(t.Context())
	assert.NoError(t, e)
	assert.Integer(t, 0, int(empty))
	h.Create(3)
	latest, f := s.LatestIdentifier(t.Context())
	assert.NoError(t, f)
	assert.Integer(t, 3, int(latest))
}
