package unit

import (
	"encoding/json"
	"github.com/funtimecoding/soil/pkg/assert"
	errorsConstant "github.com/funtimecoding/soil/pkg/errors/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosentryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosentryd/unit/base"
	"testing"
)

func TestSearchIssuesAnswersIssuesWithCursor(t *testing.T) {
	s := base.New(t)
	s.Source.AddIssue("100", "41", constant.UnresolvedStatus)
	var answer map[string]json.RawMessage
	assert.FatalOnError(
		t,
		json.Unmarshal(
			[]byte(
				s.Tools().MustCallTool(constant.SearchIssues, map[string]any{}),
			),
			&answer,
		),
	)
	var issues []map[string]any
	assert.FatalOnError(t, json.Unmarshal(answer[constant.IssuesKey], &issues))
	assert.Count(t, 1, issues)
	assert.Any(t, "100", issues[0]["id"])
	assert.String(t, `""`, string(answer[errorsConstant.Cursor]))
}
