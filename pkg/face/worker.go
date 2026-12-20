package face

import "context"

type Worker interface {
	Start(x context.Context)
	Close()
}
