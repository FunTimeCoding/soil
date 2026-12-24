package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gomonitord/unit/service_tester"
	"testing"
)

func TestServiceRejectsClaimWithoutItem(t *testing.T) {
	_, e := service_tester.New(t).Service().ClaimItem(
		t.Context(),
		"",
		"alfa@host.example",
	)
	assert.True(t, validation.Is(e))
}

func TestServiceRejectsReleaseWithoutOwner(t *testing.T) {
	assert.True(
		t,
		validation.Is(
			service_tester.New(t).Service().Release(
				t.Context(),
				"jira-ABC-1",
				"",
			),
		),
	)
}

func TestServiceClaimsThroughItsOwnDatabase(t *testing.T) {
	s := service_tester.New(t).Service()
	_, e := s.ClaimItem(t.Context(), "jira-ABC-1", "alfa@host.example")
	assert.NoError(t, e)
	v, f := s.Claims(t.Context())
	assert.NoError(t, f)
	assert.Count(t, 1, v)
}
