package configuration

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/tool/goanalyze/constant"
	"go.yaml.in/yaml/v4"
	"io/fs"
)

func Load(root string) *Configuration {
	result := &Configuration{}
	b, e := system.ReadBytes(root, constant.ConfigurationPath)

	if errors.Is(e, fs.ErrNotExist) {
		return result
	}

	errors.Panic(e)
	errors.Panic(yaml.Unmarshal(b, result))

	return result
}
