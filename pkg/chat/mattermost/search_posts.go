package mattermost

import (
	"context"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) SearchPosts(
	x context.Context,
	t *model.Team,
	terms string,
) (*model.PostList, error) {
	result, r, e := c.client.SearchPosts(x, t.Id, terms, false)

	return result, wrapError(r, e)
}
