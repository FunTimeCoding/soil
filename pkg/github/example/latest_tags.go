package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/github"
	"github.com/funtimecoding/soil/pkg/github/constant"
	"github.com/funtimecoding/soil/pkg/semantic_version"
)

func LatestTags(x context.Context) {
	c := github.NewEnvironment()
	defer c.Close()

	for _, p := range c.MustPackages(x, constant.Namespace) {
		var tags []string

		for _, v := range c.MustPackageVersions(x, p.Name) {
			tags = append(tags, v.Tags...)
		}

		latest := semantic_version.Latest(tags)

		if latest == "" {
			console.Format("%s: no semver tags\n", p.Name)

			continue
		}

		console.Format("%s: %s\n", p.Name, latest)
	}
}
