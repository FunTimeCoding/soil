package example

import (
	"context"
	"github.com/andygrunwald/go-jira"
	"github.com/funtimecoding/soil/pkg/atlassian/constant"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/tool/common"
)

func Issue() {
	j := common.Jira()
	defer j.Close()
	p := j.DefaultProjectKey()
	issueType := constant.JiraTaskType
	summary := "Stub summary"
	description := "Stub description"
	f := constant.JiraFormat.Copy()
	x := context.Background()
	var i *jira.Issue

	if true {
		i = j.MustNewIssue(x, p, issueType, summary, description)
	}

	if false {
		i = j.MustNewIssueUnverified(x, p, issueType, summary, description)
	}

	console.Line("Prepared:")
	console.Line(notation.MarshalIndent(i))

	if false {
		console.Line("Created:")
		console.Line(j.MustCreateNative(x, i).Format(f))
	}
}
