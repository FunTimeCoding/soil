package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/web/authorization/signed_user"
	"github.com/funtimecoding/soil/pkg/web/unit/known_user_tester"
	"testing"
	"time"
)

func TestCancelledSignInRecordsNoUser(t *testing.T) {
	known := known_user_tester.New(t)
	x, cancel := context.WithCancel(t.Context())
	cancel()
	assert.ErrorIs(
		t,
		known.Store().Record(
			x,
			signed_user.New(
				"alfa-subject",
				"Alfa Bravo",
				"",
				"",
				time.Now().Add(time.Hour),
			),
		),
		context.Canceled,
	)
	assert.Any(t, map[string]string{}, known.Names("alfa-subject"))
}
