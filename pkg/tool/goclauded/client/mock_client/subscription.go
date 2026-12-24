package mock_client

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/client/mock_event_subscription"
	clauded "github.com/funtimecoding/soil/pkg/tool/goclauded/face"
)

func (c *Client) Subscription(
	_ string,
	_ []string,
	_ *logger.Logger,
	_ face.Reporter,
) clauded.Subscription {
	return mock_event_subscription.New(c.events)
}
