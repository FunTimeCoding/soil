package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/github"
)

func PullRequest(x context.Context) {
	g := github.NewEnvironment()
	defer g.Close()
	u := g.MustUser(x)
	repositories := g.MustRepositories(x, u.Name)

	for _, r := range repositories {
		console.Format("Repository: %s\n", *r.Name)

		for _, p := range g.MustPullRequests(x, u.Name, *r.Name) {
			console.Format("  PR: %s\n", *p.Title)
			console.Format("  %s\n", *p.HTMLURL)
		}
	}

	if true {
		for _, r := range repositories {
			console.Format("Repository: %s\n", *r.Name)

			for _, i := range g.MustProjectIssues(x, u.Name, *r.Name) {
				console.Format("  Issue: %s\n", *i.Title)
				console.Format("  %s\n", *i.HTMLURL)
			}
		}
	}
}
