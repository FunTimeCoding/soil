package response

import "github.com/funtimecoding/soil/pkg/tool/gotelemetryd/model/error_issue"

func NewIssueDetail(v *error_issue.Issue) *IssueDetail {
	result := &IssueDetail{
		Issue:    NewIssue(v),
		Version:  v.Report.Version,
		Host:     v.Report.Host,
		Message:  v.Report.Message,
		Tags:     v.Report.Tags,
		Contexts: v.Report.Contexts,
	}

	for _, e := range v.Report.Exceptions {
		result.Exceptions = append(result.Exceptions, NewException(e))
	}

	return result
}
