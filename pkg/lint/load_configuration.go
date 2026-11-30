package lint

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/lint/constant"
	"github.com/funtimecoding/soil/pkg/markup"
	"github.com/funtimecoding/soil/pkg/system"
	"io/fs"
)

func loadConfiguration(root string) *Configuration {
	result := &Configuration{}
	b, e := system.ReadBytes(root, constant.ConfigurationPath)

	if errors.Is(e, fs.ErrNotExist) {
		return result
	}

	errors.PanicOnError(e)
	errors.PanicOnError(markup.Decode(string(b), result))

	return result
}
