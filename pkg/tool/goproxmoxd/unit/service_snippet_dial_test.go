package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/unit/service_tester"
	"testing"
)

func TestSnippetDialsUnderRequestContext(t *testing.T) {
	o := service_tester.New(t)
	s := o.Service()
	shell := o.Instance("alfa").Shell
	assert.Integer(t, 0, shell.Dialed)
	x, cancel := context.WithCancel(t.Context())
	cancel()
	_, e := s.ListSnippets(x, "alfa")
	assert.ErrorIs(t, e, context.Canceled)
	_, f := s.ListSnippets(t.Context(), "alfa")
	assert.NoError(t, f)
	assert.Integer(t, 2, shell.Dialed)
}
