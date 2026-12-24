package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/unit/whitelist_tester"
	"testing"
)

func TestCancelledCallerKeepsNoDomain(t *testing.T) {
	s := whitelist_tester.New(t).Service()
	x, cancel := context.WithCancel(t.Context())
	cancel()
	e := s.Keep(x, "alfa.example")
	entries, f := s.Entries(t.Context())
	assert.NoError(t, f)
	assert.Count(t, 0, entries)
	assert.ErrorIs(t, e, context.Canceled)
}
