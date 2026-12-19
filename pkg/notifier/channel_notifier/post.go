package channel_notifier

import "context"

type Post func(
	x context.Context,
	channel string,
	text string,
) error
