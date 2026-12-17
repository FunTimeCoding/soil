package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/gmail"
	gmailConstant "github.com/funtimecoding/soil/pkg/gmail/constant"
	"github.com/funtimecoding/soil/pkg/interrupt"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			c := gmail.NewEnvironment().Load(x)
			defer c.Close()
			r := c.Unread()
			console.Format("Unread (%d):\n", len(r.Messages))

			for _, m := range r.Messages {
				var subject string

				for _, h := range c.Message(m).Payload.Headers {
					if h.Name == gmailConstant.SubjectHeader {
						subject = h.Value

						break
					}
				}

				console.Format("- %s\n", subject)
			}
		},
	)
}
