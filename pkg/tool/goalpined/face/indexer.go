package face

import "context"

type Indexer interface {
	Index(
		x context.Context,
		directory string,
		keyPath string,
	) error
}
