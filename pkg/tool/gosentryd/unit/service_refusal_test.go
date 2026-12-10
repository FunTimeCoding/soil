package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/gosentryd/unit/service_tester"
	"testing"
)

func TestQuietRefusalIsNotCapturedByGuard(t *testing.T) {
	s := service_tester.New(t)
	v := s.Service()
	_, e := v.Issue(t.Context(), "100")
	assert.True(t, not_found.Is(e))
	f := v.DeleteIssue(t.Context(), "200")
	assert.True(t, not_found.Is(f))
	assert.Count(t, 0, s.Reporter.Events())
}
