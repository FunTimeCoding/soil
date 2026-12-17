package gitlab

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/gitlab/constant"
	"github.com/funtimecoding/soil/pkg/gitlab/project"
	"github.com/funtimecoding/soil/pkg/gitlab/types/project_query"
	"gitlab.com/gitlab-org/api/client-go/v3"
)

func (c *Client) Project(
	x context.Context,
	q *project_query.Query,
) (*project.Project, error) {
	s := q.Criteria()

	switch s.Criterion {
	case constant.ProjectIdentifierCriterion:
		return c.cachedProject(x, s.Identifier)
	case constant.ProjectPathCriterion:
		result, _, e := c.client.Projects.GetProject(
			s.Path,
			nil,
			gitlab.WithContext(x),
		)

		if e != nil {
			return nil, wrapError(e)
		}

		return project.New(result), nil
	default:
		return nil, validation.New(constant.ProjectQueryUnset)
	}
}
