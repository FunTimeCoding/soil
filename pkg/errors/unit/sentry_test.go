package unit

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry"
	rawSentry "github.com/getsentry/sentry-go"
	"testing"
)

func TestCapture(t *testing.T) {
	sentry.Capture(rawSentry.CurrentHub(), nil)
}
