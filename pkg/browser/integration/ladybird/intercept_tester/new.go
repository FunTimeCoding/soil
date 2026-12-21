package intercept_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/browser/ladybird"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/ladybird_option"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/message"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/response"
	"github.com/funtimecoding/soil/pkg/notation"
	"testing"
)

func New(t *testing.T) *Tester {
	t.Helper()
	result := &Tester{blocked: make(chan *response.RequestEvent, 16), t: t}
	o := ladybird_option.New()
	o.Event = func(r *message.Reply) {
		if r.Method != constant.LadybirdRequestEvent {
			return
		}

		v := response.NewRequestEvent()

		if notation.DecodeBytes(r.Parameters, v) == nil && v.IsBlocked {
			result.blocked <- v
		}
	}
	result.Client = ladybird.New(o)
	result.Client.Start(t.Context())
	t.Cleanup(result.Client.Close)
	assert.NoError(
		t,
		result.Client.Subscribe(t.Context(), constant.LadybirdRequestEvent),
	)

	return result
}
