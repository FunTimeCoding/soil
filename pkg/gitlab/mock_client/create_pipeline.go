package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/gitlab/pipeline_detail"
	"gitlab.com/gitlab-org/api/client-go/v3"
	"strconv"
)

func (c *Client) CreatePipeline(
	x context.Context,
	project int64,
	reference string,
	variables []*gitlab.PipelineVariableOptions,
) (*pipeline_detail.Detail, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	if e := c.failures.Wait(x); e != nil {
		return nil, e
	}

	c.record("CreatePipeline", strconv.FormatInt(project, 10), reference)
	c.recordVariables(variables)

	return nil, nil
}
