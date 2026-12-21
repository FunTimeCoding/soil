package ladybird

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester"
)

func (c *Client) driverRequester() *requester.Requester {
	return requester.New(
		locator.NewOrigin(join.Empty(webConstant.InsecurePrefix, c.address)),
	).WithClient(c.pool.ExchangeClient()).WithBackoff(0)
}
