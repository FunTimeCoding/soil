package mattermost

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/constant"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/post"
	"github.com/mattermost/mattermost/server/public/model"
	"time"
)

func (c *Client) Posts(
	x context.Context,
	h *model.Channel,
	since time.Time,
) ([]*post.Post, error) {
	var posts []*model.Post
	seen := make(map[string]bool)
	cursor := since

	for range constant.MattermostSinceChunkLimit {
		chunk, e := c.postsSinceChunk(x, h, cursor)

		if e != nil {
			return nil, e
		}

		var newest time.Time

		for _, v := range chunk {
			if time.UnixMilli(v.CreateAt).Before(since) {
				continue
			}

			if seen[v.Id] {
				continue
			}

			seen[v.Id] = true
			posts = append(posts, v)

			if t := time.UnixMilli(v.CreateAt); t.After(newest) {
				newest = t
			}
		}

		if len(chunk) < constant.MattermostSinceChunkThreshold ||
			newest.IsZero() {
			break
		}

		cursor = newest
	}

	result := post.NewSlice(posts)
	f := c.Enrich(x, result)

	if f != nil {
		return nil, f
	}

	return result, nil
}
