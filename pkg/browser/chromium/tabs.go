package chromium

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/chromium/tab"
	"github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
)

func (c *Client) Tabs(x context.Context) ([]*tab.Tab, error) {
	var result []*tab.Tab

	if e := c.requester.Notation(
		request.Get(constant.ChromiumNotationPath).WithContext(x),
		&result,
	); e != nil {
		return nil, e
	}

	return result, nil
}
