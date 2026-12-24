package constant

import "github.com/funtimecoding/soil/pkg/strings/join"

const (
	FormerCreateTimeColumn = "created_at"
	CreateTimeColumn       = "create_time"
	StartColumn            = "start"
)

var (
	RetainedCondition = join.Empty(CreateTimeColumn, " > ?")
	ExpiredCondition  = join.Empty(CreateTimeColumn, " < ?")
	NewestRunOrder    = join.Empty(CreateTimeColumn, " desc")
	NewestPauseOrder  = join.Empty(StartColumn, " desc")
)
