package rooted

import "context"

func Marked() context.Context {
	return context.Background() // goanalyze:ignore root_context
}
