package connection

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assistant/message"
)

type Subscriber func(
	x context.Context,
	m *message.Message,
)
