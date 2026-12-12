package reshape

import (
	openapiConstant "github.com/funtimecoding/soil/pkg/openapi/constant"
	"strings"
)

func references(node any) []string {
	var result []string

	switch v := node.(type) {
	case map[string]any:
		for key, child := range v {
			if text, okay := child.(string); okay && key == openapiConstant.ReferenceKey {
				if name, found := strings.CutPrefix(
					text,
					openapiConstant.SchemaReference,
				); found {
					result = append(result, name)
				}

				continue
			}

			result = append(result, references(child)...)
		}
	case []any:
		for _, child := range v {
			result = append(result, references(child)...)
		}
	}

	return result
}
