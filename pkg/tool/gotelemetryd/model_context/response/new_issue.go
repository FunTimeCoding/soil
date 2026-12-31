package response

import (
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/model/error_issue"
	"time"
)

func NewIssue(v *error_issue.Issue) *Issue {
	return &Issue{
		Identifier: v.Identifier,
		Title:      v.Title,
		Level:      v.Level,
		Service:    v.Service,
		Count:      v.Count,
		FirstTime:  v.FirstTime.Format(time.RFC3339),
		LastTime:   v.LastTime.Format(time.RFC3339),
	}
}
