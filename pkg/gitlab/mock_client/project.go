package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/gitlab/constant"
	"github.com/funtimecoding/soil/pkg/gitlab/project"
	"github.com/funtimecoding/soil/pkg/gitlab/types/project_query"
)

func (c *Client) Project(
	_ context.Context,
	q *project_query.Query,
) (*project.Project, error) {
	if q.Criteria().Criterion == constant.ProjectPathCriterion {
		return nil, c.Failure
	}

	return nil, nil
}
