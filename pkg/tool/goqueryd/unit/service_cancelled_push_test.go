package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/unit/service_tester"
	"testing"
)

func TestCancelledCallerPushesNoDocument(t *testing.T) {
	q := service_tester.New(t)
	x, cancel := context.WithCancel(t.Context())
	cancel()
	_, e := q.Service().PushDocument(
		x,
		"notes",
		"alfa.md",
		"# Alfa\n\nzulu.\n",
		nil,
	)
	assert.Integer(t, 0, q.Status().TotalDocuments)
	assert.ErrorIs(t, e, context.Canceled)
}
