package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assistant"
	"github.com/funtimecoding/soil/pkg/assistant/message"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/log/logger"
)

func Listen(x context.Context) {
	a := assistant.NewEnvironment(
		logger.New(x),
		memory.New(),
		assistant.WithSubscriber(
			func(_ context.Context, m *message.Message) {
				if m.Event == nil {
					console.Format("non-event message: %s\n", m.Type)

					return
				}

				console.Format("%s %s\n", m.Type, m.Event.Origin)
				console.Format("  Time: %s\n", m.Event.Time)
				console.Format("  Raw: %s\n", string(m.Event.Raw))
				console.Line()
			},
		),
	)
	defer a.Close()
	a.Start(x)
	<-x.Done()
}
