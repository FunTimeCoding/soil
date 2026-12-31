package response

import "github.com/funtimecoding/soil/pkg/tool/gotelemetryd/model/error_issue"

func NewIssueSlice(v []*error_issue.Issue) []*Issue {
	result := make([]*Issue, 0, len(v))

	for _, i := range v {
		result = append(result, NewIssue(i))
	}

	return result
}
