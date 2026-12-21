package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/browser/unit/ladybird_tester"
	"strings"
	"testing"
	"time"
)

func TestCancelledCallerLeavesLadybirdConnectionUsable(t *testing.T) {
	l := ladybird_tester.New(t)
	l.Server.Answer(constant.LadybirdTreeMethod, `{"contexts":[]}`)
	l.Server.Pause()
	_, f := l.Client.Tree(t.Context())
	assert.NoError(t, f)
	x, cancel := context.WithCancel(t.Context())
	ended := make(chan error, 1)
	go func() {
		_, e := l.Client.Evaluate(x, "c1", strings.Repeat("a", 32<<20))
		ended <- e
	}()
	time.Sleep(200 * time.Millisecond)
	cancel()
	time.Sleep(100 * time.Millisecond)
	l.Server.Resume()
	assert.ErrorIs(t, <-ended, context.Canceled)
	_, g := l.Client.Tree(t.Context())
	assert.NoError(t, g)
}
