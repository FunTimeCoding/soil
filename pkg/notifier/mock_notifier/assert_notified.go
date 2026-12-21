package mock_notifier

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"testing"
)

func AssertNotified(
	t *testing.T,
	expect []string,
	n *Notifier,
) {
	t.Helper()
	assert.Count(t, len(expect), n.Notified)

	for i, e := range expect {
		assert.String(t, e, n.Notified[i])
	}
}
