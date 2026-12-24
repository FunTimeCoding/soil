package claim

import (
	"github.com/funtimecoding/soil/pkg/bubbletea/model/monitor/claim/message"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/peer/outage_tracker/outage_edge"
)

func (c *Connection) Crossed(x *outage_edge.Edge) {
	if !x.Unreachable {
		return
	}

	c.deliver(message.Message{Error: unavailable.Format("%s", x)})
}
