package gomcp

import (
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/notation"
)

func toolArguments(arguments []string) (map[string]any, error) {
	result := map[string]any{}

	if len(arguments) == 0 {
		return result, nil
	}

	if e := notation.DecodeBytes([]byte(arguments[0]), &result); e != nil {
		return nil, validation.New(
			"tool arguments are not a JSON object: %v",
			e,
		)
	}

	return result, nil
}
