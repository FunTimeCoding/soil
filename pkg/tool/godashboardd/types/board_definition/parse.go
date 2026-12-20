package board_definition

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/constant"
	"go.yaml.in/yaml/v4"
)

func Parse(document []byte) *Definition {
	result := &Definition{}
	errors.PanicOnError(yaml.Unmarshal(document, result))

	if result.Tail.Columns == 0 {
		result.Tail.Columns = constant.DefaultTailColumns
	}

	result.validate()

	return result
}
