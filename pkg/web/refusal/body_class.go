package refusal

import (
	"encoding/json"
	errorsConstant "github.com/funtimecoding/soil/pkg/errors/constant"
	"slices"
)

func BodyClass(body []byte) string {
	var fields map[string]any

	if json.Unmarshal(body, &fields) != nil {
		return ""
	}

	result, _ := fields[errorsConstant.ClassField].(string)

	if !slices.Contains(errorsConstant.CarriedClasses, result) {
		return ""
	}

	return result
}
