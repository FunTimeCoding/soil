package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/prometheus/unit/history_tester"
	"testing"
)

func TestNewerWalksForwardInIdentifierOrder(t *testing.T) {
	h := history_tester.New(t)
	s := h.Store
	h.Create(3)
	first, e := s.Newer(0, 2)
	assert.FatalOnError(t, e)
	assert.Count(t, 2, first)
	assert.Integer(t, 1, int(first[0].Identifier))
	assert.Integer(t, 2, int(first[1].Identifier))
	rest, f := s.Newer(first[1].Identifier, 2)
	assert.FatalOnError(t, f)
	assert.Count(t, 1, rest)
	assert.Integer(t, 3, int(rest[0].Identifier))
	done, g := s.Newer(rest[0].Identifier, 2)
	assert.FatalOnError(t, g)
	assert.Count(t, 0, done)
}

func TestByIdentifiersSkipsUnknownOnes(t *testing.T) {
	h := history_tester.New(t)
	s := h.Store
	h.Create(3)
	result, e := s.ByIdentifiers([]uint{3, 1, 99})
	assert.FatalOnError(t, e)
	assert.Count(t, 2, result)
	assert.Integer(t, 1, int(result[0].Identifier))
	assert.Integer(t, 3, int(result[1].Identifier))
}

func TestLatestIdentifierIsHead(t *testing.T) {
	h := history_tester.New(t)
	s := h.Store
	empty, e := s.LatestIdentifier()
	assert.FatalOnError(t, e)
	assert.Integer(t, 0, int(empty))
	h.Create(3)
	latest, f := s.LatestIdentifier()
	assert.FatalOnError(t, f)
	assert.Integer(t, 3, int(latest))
}
