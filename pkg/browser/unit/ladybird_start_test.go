package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/ladybird_option"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/request"
	"github.com/funtimecoding/soil/pkg/browser/unit/ladybird_tester"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"testing"
	"time"
)

func TestLadybirdBuildsWithoutOpening(t *testing.T) {
	l := ladybird_tester.Unstarted(t)
	_, e := l.Client.Tree(t.Context())
	assert.True(t, unavailable.Is(e))
	assert.Count(t, 0, l.Server.Methods())
}

func TestLadybirdStartAppliesSessionSetup(t *testing.T) {
	l := ladybird_tester.Unstarted(
		t,
		func(o *ladybird_option.Option) {
			o.Events = []string{constant.LadybirdDestroyedEvent}
			o.Preloads = []*request.Preload{
				request.NewPreload("() => {}", "alfa"),
			}
		},
	)
	l.Server.Answer(constant.LadybirdSubscribeMethod, `{}`)
	l.Server.Answer(constant.LadybirdPreloadMethod, `{"script":"s1"}`)
	l.Client.Start(t.Context())
	assert.Strings(
		t,
		[]string{"session.subscribe", "script.addPreloadScript"},
		l.Server.Methods(),
	)
}

func TestCancelledStartEndsLadybirdConnection(t *testing.T) {
	l := ladybird_tester.Unstarted(t)
	l.Server.Answer(constant.LadybirdTreeMethod, `{"contexts":[]}`)
	x, cancel := context.WithCancel(t.Context())
	l.Client.Start(x)
	_, e := l.Client.Tree(t.Context())
	assert.NoError(t, e)
	cancel()
	y, stop := context.WithTimeout(t.Context(), time.Second)
	defer stop()
	_, f := l.Client.Tree(y)
	assert.True(t, unavailable.Is(f))
}

func TestLadybirdClosesTwice(t *testing.T) {
	l := ladybird_tester.New(t)
	l.Client.Close()
	l.Client.Close()
}
