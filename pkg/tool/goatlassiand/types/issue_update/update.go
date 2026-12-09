package issue_update

import "github.com/funtimecoding/soil/pkg/atlassian/jira/issue"

type Update struct {
	Old              *issue.Issue
	New              *issue.Issue
	CustomFieldNames []string
}
