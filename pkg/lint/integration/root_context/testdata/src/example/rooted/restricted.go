package rooted

import "context"

func Restricted() context.Context {
	return context.Background() // goanalyze:ignore restricted_call
}
