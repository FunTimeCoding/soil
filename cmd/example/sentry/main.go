package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/sentry/example"
	"github.com/funtimecoding/soil/pkg/interrupt"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			example.Whoami(x)

			if false {
				example.Capture()
				example.Issue(x)
				example.TrackedIssue(x)
				example.Organization(x)
				example.Project(x)
			}
		},
	)
}
