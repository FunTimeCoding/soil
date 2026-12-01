package mock_client

import (
	"github.com/funtimecoding/soil/pkg/atlassian/jira/basic/response"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/issue"
)

func responses(v []*issue.Issue) []*response.Issue {
	result := []*response.Issue{}

	for _, i := range v {
		result = append(result, response.NewIssue(i.Key))
	}

	return result
}
