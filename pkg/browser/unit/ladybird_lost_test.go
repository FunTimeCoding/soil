package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/browser/unit/ladybird_tester"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"testing"
)

func TestLadybirdLostBrowserConnectionUnavailable(t *testing.T) {
	l := ladybird_tester.New(t)
	l.Server.Refuse(
		constant.LadybirdTreeMethod,
		constant.LadybirdUnknownError,
		constant.LadybirdConnectionLost,
	)
	_, e := l.Client.Tree(t.Context())
	assert.True(t, unavailable.Is(e))
}

func TestLadybirdClosedSocketUnavailable(t *testing.T) {
	l := ladybird_tester.New(t)
	l.Server.Answer(constant.LadybirdTreeMethod, `{"contexts":[]}`)
	_, e := l.Client.Tree(t.Context())
	assert.NoError(t, e)
	l.Server.Drop()
	assert.Eventually(
		t,
		func() bool {
			_, f := l.Client.Tree(t.Context())

			return unavailable.Is(f)
		},
	)
}
