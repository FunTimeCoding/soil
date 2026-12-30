package face

import "context"

type TopStatsParser interface {
	WriteReport(
		x context.Context,
		workdir string,
		template string,
	) error
}
