package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/lifecycle/cancel_scope"
	"testing"
)

func TestScopeCancelsWithoutOpening(t *testing.T) {
	l := cancel_scope.New()
	l.Cancel()
	_, running := l.Context()
	assert.False(t, running)
}

func TestScopeOpenedTwiceIsOne(t *testing.T) {
	l := cancel_scope.New()
	first := l.Open(t.Context())
	second := l.Open(t.Context())
	l.Cancel()
	assert.Error(t, first.Err())
	assert.Error(t, second.Err())
}

func TestScopeEndsWithItsParent(t *testing.T) {
	l := cancel_scope.New()
	parent, cancel := context.WithCancel(t.Context())
	x := l.Open(parent)
	assert.FatalOnError(t, x.Err())
	cancel()
	<-x.Done()
}

func TestScopeRunsBetweenOpenAndCancel(t *testing.T) {
	l := cancel_scope.New()
	_, before := l.Context()
	x := l.Open(t.Context())
	current, during := l.Context()
	l.Cancel()
	_, after := l.Context()
	assert.False(t, before)
	assert.True(t, during)
	assert.True(t, current == x)
	assert.False(t, after)
	assert.Error(t, x.Err())
}

func TestScopeOpenedAfterCancelIsOver(t *testing.T) {
	l := cancel_scope.New()
	l.Cancel()
	assert.Error(t, l.Open(t.Context()).Err())
}
