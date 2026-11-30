package common

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/gitlab/face"
	"github.com/funtimecoding/soil/pkg/gitlab/project"
)

func FindProject(
	x context.Context,
	c face.GitLabClient,
	owner string,
	repository string,
) (*project.Project, error) {
	p := c.MustProjectByName(x, owner, repository)

	if p == nil {
		return nil, fmt.Errorf("repository not found: %s/%s", owner, repository)
	}

	return p, nil
}
