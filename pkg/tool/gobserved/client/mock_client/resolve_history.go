package mock_client

import (
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
	"time"
)

func (c *Client) ResolveHistory(
	identifier int,
	end time.Time,
) {
	for i := range c.records {
		if c.records[i].Identifier == identifier {
			c.records[i].End = new(end.Format(time.RFC3339))
			c.records[i].Status = client.Resolved
		}
	}
}
