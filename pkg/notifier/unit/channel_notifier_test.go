package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/unit/reporter_tester"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/notifier/channel_notifier"
	"github.com/funtimecoding/soil/pkg/strings/join/key_value"
	"io"
	"testing"
)

func TestNotificationOutlivesItsCaller(t *testing.T) {
	var posted []string
	n := channel_notifier.New(
		"alfa",
		"bravo",
		func(
			x context.Context,
			channel string,
			text string,
		) error {
			if e := x.Err(); e != nil {
				return e
			}

			posted = append(posted, key_value.Space(channel, text))

			return nil
		},
		logger.New(t.Context()),
		reporter_tester.New(t).Printing(io.Discard),
	)
	x, cancel := context.WithCancel(t.Context())
	cancel()
	n.Notify(x, "charlie %d", 1)
	assert.Strings(t, []string{"alfa bravo charlie 1"}, posted)
}
