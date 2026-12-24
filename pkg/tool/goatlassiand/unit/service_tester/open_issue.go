package service_tester

import (
	"github.com/andygrunwald/go-jira"
	atlassianConstant "github.com/funtimecoding/soil/pkg/atlassian/constant"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/issue"
)

func OpenIssue(key string) *issue.Issue {
	r := issue.Raw(key)
	r.Fields.Status = &jira.Status{
		Name:           atlassianConstant.JiraNew,
		StatusCategory: jira.StatusCategory{Key: "new"},
	}

	return issue.New(r, issue.FixtureOption())
}
