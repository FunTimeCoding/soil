package teams

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/chat/teams/destination"
	"github.com/funtimecoding/soil/pkg/chat/teams/member"
	"github.com/funtimecoding/soil/pkg/chat/teams/message"
	"github.com/funtimecoding/soil/pkg/chat/teams/outgoing"
	"github.com/funtimecoding/soil/pkg/chat/teams/response"
)

func (c *Client) Post(
	x context.Context,
	d *destination.Destination,
	text string,
	mentioned []*member.Member,
) (*message.Message, error) {
	body, e := outgoing.New(text, mentioned)

	if e != nil {
		return nil, e
	}

	var sent response.Message

	if f := c.graph.Post(x, d.MessagesPath(), body, &sent); f != nil {
		return nil, f
	}

	result := importMessages([]response.Message{sent})

	if len(result) == 0 {
		return nil, fmt.Errorf(
			"graph answered no message for %s",
			d.MessagesPath(),
		)
	}

	return result[0], nil
}
