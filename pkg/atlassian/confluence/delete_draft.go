package confluence

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/constant"
)

func (c *Client) DeleteDraft(
	x context.Context,
	pageIdentifier string,
) error {
	return c.basic.Delete(
		x,
		c.basic.Base().Copy().Path(
			"%s/%s",
			constant.ConfluencePage,
			pageIdentifier,
		).Set(constant.ConfluenceDraftParameter, "true").String(),
	)
}
