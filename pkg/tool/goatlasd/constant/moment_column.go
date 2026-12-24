package constant

import "github.com/funtimecoding/soil/pkg/strings/join"

const (
	OldObserveTimeColumn = "seen_at"
	OldStartTimeColumn   = "since"
)

var (
	SweepCondition = join.Empty(
		SourceColumn,
		" = ? and ",
		ObserveTimeColumn,
		" < ?",
	)
	DependencySweepCondition = join.Empty(ObserveTimeColumn, " < ?")
)
