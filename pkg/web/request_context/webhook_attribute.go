package request_context

import (
	"github.com/funtimecoding/soil/pkg/strings/join/key_value"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"log/slog"
	"strings"
)

func (c *Context) WebhookAttribute() []slog.Attr {
	result := append(
		c.Attribute(),
		slog.Int(constant.TelemetryBodySize, len(c.Body())),
		slog.String(constant.TelemetryBody, c.loggedBody()),
	)

	for k, v := range c.request.Header {
		if c.credentialHeader(k) {
			v = []string{constant.TelemetryRedacted}
		}

		result = append(
			result,
			slog.Any(
				key_value.Dot(
					constant.TelemetryHeaderPrefix,
					strings.ToLower(k),
				),
				v,
			),
		)
	}

	return result
}
