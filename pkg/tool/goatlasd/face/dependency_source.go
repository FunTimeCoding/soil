package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/dependency"
)

type DependencySource interface {
	Dependencies(x context.Context) ([]*dependency.Dependency, error)
	Reachable(x context.Context) error
	Address() string
	Close()
}
