package chromium

import (
	"github.com/funtimecoding/soil/pkg/browser/chromium/protocol"
	"github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/browser/face"
)

func (c *Client) Page(identifier string) face.ChromiumProtocolClient {
	return protocol.NewIdentifier(
		c,
		identifier,
	).WithTimeout(constant.ChromiumTargetTimeout)
}
