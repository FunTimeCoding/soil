package face

import (
	"context"
	"time"
)

type TopStatsParser interface {
	Parse(
		x context.Context,
		workdir string,
		date time.Time,
	) error
	Import(
		x context.Context,
		template string,
		workdir string,
	) error
}
