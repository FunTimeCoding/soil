package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/gitlab/constant"
	"github.com/funtimecoding/soil/pkg/gitlab/merge_request_detail"
	"gitlab.com/gitlab-org/api/client-go/v3"
	"time"
)

func (c *Client) MergeMergeRequest(
	_ context.Context,
	project int64,
	identifier int64,
	sha string,
) (*merge_request_detail.Detail, error) {
	if sha == "" {
		return nil, validation.New("sha is required")
	}

	if c.Failure != nil {
		return nil, c.Failure
	}

	for _, v := range c.details {
		if v.ProjectID != project || v.IID != identifier {
			continue
		}

		if v.State != constant.OpenedState ||
			v.DetailedMergeStatus != constant.MergeableStatus {
			return nil, conflict.Format(
				"merge refused, see detailed_merge_status: %s",
				v.DetailedMergeStatus,
			)
		}

		if v.SHA != sha {
			return nil, conflict.Format(
				"SHA does not match HEAD of source branch",
			)
		}

		at := time.Now()
		v.State = constant.MergedState
		v.MergedAt = &at
		v.MergeUser = &gitlab.BasicUser{Username: constant.MockUser}

		return merge_request_detail.New(v), nil
	}

	return nil, not_found.Format("merge request %d!%d", project, identifier)
}
