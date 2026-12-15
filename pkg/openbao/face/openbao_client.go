package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/openbao/status"
)

type OpenbaoClient interface {
	Health(x context.Context) (*status.Status, error)
	List(
		x context.Context,
		path string,
	) ([]string, error)
	Read(
		x context.Context,
		path string,
	) (map[string]string, error)
	Put(
		x context.Context,
		path string,
		values map[string]string,
	) error
	Delete(
		x context.Context,
		path string,
	) error
	Reachable(x context.Context) error
	Address() string
	Close()
}
