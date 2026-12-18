package hub

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/github/face"
	"github.com/funtimecoding/soil/pkg/github/image"
)

func Image(
	x context.Context,
	c face.GitHubClient,
	namespace string,
	repository string,
) {
	for _, p := range c.MustPackages(x, namespace) {
		if p.Repository != repository {
			continue
		}

		for _, v := range c.MustPackageVersions(x, p.Name) {
			if image.HasLatest(v) {
				continue
			}

			console.Format("Delete image: %s@%s\n", p.Name, v.Digest)
			c.MustDeletePackageVersion(x, p.Name, v.Identifier)
		}
	}
}
