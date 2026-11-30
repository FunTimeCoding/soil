package hub

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/github/face"
	"github.com/funtimecoding/soil/pkg/github/tag"
)

func Tag(
	c face.GitHubClient,
	namespace string,
	repository string,
) error {
	tags := c.MustTags(namespace, repository)
	latestTag := tag.Latest(tags)

	if latestTag == nil {
		return fmt.Errorf(
			"could not find latest tag for %s/%s",
			namespace,
			repository,
		)
	}

	for _, t := range tags {
		if t.Name == latestTag.Name {
			continue
		}

		console.Format("Delete tag: %s\n", *t.Name)
		c.MustDeleteTag(namespace, repository, *t.Name)
	}

	return nil
}
