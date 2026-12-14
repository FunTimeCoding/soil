package face

import (
	"context"
	"log/slog"
)

type Webhook interface {
	LogWebhook(
		x context.Context,
		l *slog.Logger,
	)
}
