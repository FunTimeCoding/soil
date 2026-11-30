package gitlab

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/gitlab/merge_request_detail"
	"gitlab.com/gitlab-org/api/client-go/v3"
)

func (c *Client) MergeMergeRequest(
	x context.Context,
	project int64,
	identifier int64,
	sha string,
) (*merge_request_detail.Detail, error) {
	if sha == "" {
		return nil, validation.New("sha is required")
	}

	result, _, e := c.client.MergeRequests.AcceptMergeRequest(
		project,
		identifier,
		&gitlab.AcceptMergeRequestOptions{SHA: &sha},
		gitlab.WithContext(x),
	)

	if e != nil {
		return nil, wrapMergeError(e)
	}

	return merge_request_detail.New(result), nil
}
