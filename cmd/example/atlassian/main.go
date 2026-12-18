package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/confluence/example"
	jira "github.com/funtimecoding/soil/pkg/atlassian/jira/example"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/example/search"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/example/token_check"
	opsgenie "github.com/funtimecoding/soil/pkg/atlassian/opsgenie/example"
	"github.com/funtimecoding/soil/pkg/interrupt"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			jira.WatchedState(x)

			if false {
				jira.Changelog(x)
				example.Overview(x)
				example.Export(x)
				example.Page(x)
				example.Search(x)
				example.Watch(x)
				example.Label(x)
				example.Search(x)
				example.Space(x)
				example.User(x)
				jira.Customer(x)
				jira.Issue(x)
				search.Search(x)
				jira.Watch(x)
				jira.WatchedState(x)
				jira.CustomValue(x)
				token_check.TokenCheck(x)
				opsgenie.AddResponder(x)
				opsgenie.Alert(x)
			}
		},
	)
}
