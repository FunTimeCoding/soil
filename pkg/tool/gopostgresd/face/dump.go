package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/types/postgres_instance"
)

type Dump interface {
	Dump(
		x context.Context,
		i *postgres_instance.Instance,
		path string,
	) error
	Count(
		x context.Context,
		path string,
	) (int, error)
	Restore(
		x context.Context,
		i *postgres_instance.Instance,
		database string,
		path string,
		clean bool,
	) error
}
