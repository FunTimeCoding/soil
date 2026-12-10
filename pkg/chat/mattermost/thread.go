package mattermost

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/constant"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/post"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) Thread(
	x context.Context,
	p *model.Post,
) ([]*post.Post, error) {
	if p.ReplyCount == 0 {
		return []*post.Post{}, nil
	}

	list, r, e := c.client.GetPostThread(
		x,
		p.Id,
		constant.MattermostEmptyEntityTag,
		false,
	)

	if e != nil {
		return nil, wrapError(r, e)
	}

	var posts []*model.Post

	for i, o := range post.FromList(list, true) {
		if i == 0 {
			continue
		}

		posts = append(posts, o)
	}

	result := post.NewSlice(posts)
	f := c.Enrich(x, result)

	if f != nil {
		return nil, f
	}

	return result, nil
}
