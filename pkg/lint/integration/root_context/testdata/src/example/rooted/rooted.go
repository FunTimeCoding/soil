package rooted

import "context"

func Root() context.Context {
	return context.Background()
}
