package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/unit/store_tester"
	"testing"
)

func TestCancelledCallerSetsNoLabel(t *testing.T) {
	s := store_tester.New(t)
	x, cancel := context.WithCancel(t.Context())
	cancel()
	_, e := s.SetLabel(x, "dcim.device", 7, "owner", "admin")
	assert.Error(t, e)
	labels, f := s.Labels(t.Context(), "dcim.device", 7)
	assert.NoError(t, f)
	assert.Count(t, 0, labels)
}
