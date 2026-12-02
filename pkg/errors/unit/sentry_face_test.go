package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/sentry/face"
	"github.com/funtimecoding/soil/pkg/errors/sentry/mock_client"
	"github.com/funtimecoding/soil/pkg/errors/unit/sentry_tester"
	"testing"
)

func TestSentryClientAndItsMockShareFace(t *testing.T) {
	c := sentry_tester.New(t).Client("https://sentry.example")
	m := mock_client.New(t)
	faces := []face.SentryClient{c, m}
	assert.Count(t, 2, faces)
}
