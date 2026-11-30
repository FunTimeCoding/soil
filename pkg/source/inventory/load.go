package inventory

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/system"
	"go.yaml.in/yaml/v4"
)

func Load(path string) *Inventory {
	result := &Inventory{}
	errors.PanicOnError(
		yaml.Unmarshal(system.MustReadBytesUnsafe(path), result),
	)

	return result
}
