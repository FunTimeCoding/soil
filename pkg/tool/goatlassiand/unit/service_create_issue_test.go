package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/unit/service_tester"
	"testing"
)

func TestUnknownAssigneeCreatesNoIssue(t *testing.T) {
	s := service_tester.New(t)
	_, e := s.Service().CreateIssue(
		t.Context(),
		"ALFA",
		"Task",
		"Broken login",
		"",
		"ghost",
		nil,
		nil,
	)
	assert.True(t, not_found.Is(e))
	assert.Count(t, 0, s.Jira.Issues)
}
