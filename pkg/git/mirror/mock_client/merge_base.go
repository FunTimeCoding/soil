package mock_client

import (
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/git/constant"
	"slices"
)

func (c *Client) MergeBase(commit string) (string, error) {
	hash, e := c.resolve(commit)

	if e != nil {
		return "", e
	}

	headAncestors := c.ancestors(c.head)

	for _, ancestor := range c.ancestors(hash) {
		if slices.Contains(headAncestors, ancestor) {
			return ancestor, nil
		}
	}

	return "", conflict.Format(constant.UnrelatedFormat, commit)
}
