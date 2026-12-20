package face

import "context"

type Component interface {
	Start(x context.Context)
	Close()
}
