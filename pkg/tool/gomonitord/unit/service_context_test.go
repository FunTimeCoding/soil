package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gomonitord/unit/service_tester"
	"testing"
)

func TestCancelledCallerClaimsNothing(t *testing.T) {
	s := service_tester.New(t).Service()
	x, cancel := context.WithCancel(t.Context())
	cancel()
	_, e := s.ClaimItem(x, "jira-ABC-1", "alfa@host.example")
	claims, f := s.Claims(t.Context())
	assert.NoError(t, f)
	assert.Count(t, 0, claims)
	assert.ErrorIs(t, e, context.Canceled)
}
