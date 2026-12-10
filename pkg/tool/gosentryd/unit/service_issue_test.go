package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/gosentryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosentryd/unit/service_tester"
	"testing"
)

func TestUpdateIssueChangesStoredStatus(t *testing.T) {
	o := service_tester.New(t)
	o.Source.AddIssue("100", "41", constant.UnresolvedStatus)
	s := o.Service()
	_, e := s.UpdateIssue(t.Context(), "100", constant.ResolvedStatus, "")
	assert.FatalOnError(t, e)
	issue, f := s.Issue(t.Context(), "100")
	assert.FatalOnError(t, f)
	assert.String(t, "resolved", issue.Status)
}

func TestDeletedIssueIsNotFound(t *testing.T) {
	o := service_tester.New(t)
	o.Source.AddIssue("100", "41", constant.UnresolvedStatus)
	o.Source.AddIssue("200", "41", constant.UnresolvedStatus)
	s := o.Service()
	assert.FatalOnError(t, s.DeleteIssue(t.Context(), "100"))
	_, e := s.Issue(t.Context(), "100")
	assert.True(t, not_found.Is(e))
	remaining, f := s.SearchIssues(t.Context(), "", "", 0, "")
	assert.FatalOnError(t, f)
	assert.Count(t, 1, remaining.Items)
	assert.String(t, "200", remaining.Items[0].Identifier)
}

func TestUpdatingMissingIssueIsNotFound(t *testing.T) {
	_, e := service_tester.New(t).Service().UpdateIssue(
		t.Context(),
		"999",
		constant.ResolvedStatus,
		"",
	)
	assert.True(t, not_found.Is(e))
}
