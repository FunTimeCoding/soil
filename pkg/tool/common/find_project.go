package common

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/gitlab/face"
	"github.com/funtimecoding/soil/pkg/gitlab/project"
	"github.com/funtimecoding/soil/pkg/gitlab/types/project_query"
	"github.com/funtimecoding/soil/pkg/strings/join"
)

func FindProject(
	x context.Context,
	c face.GitLabClient,
	owner string,
	repository string,
) (*project.Project, error) {
	p := c.MustProject(
		x,
		project_query.New().Path(join.Slash([]string{owner, repository})),
	)

	if p == nil {
		return nil, fmt.Errorf("repository not found: %s/%s", owner, repository)
	}

	return p, nil
}
