package prometheus

import "github.com/funtimecoding/soil/pkg/prometheus/constant"

func selectorNames(
	node any,
	result []string,
) []string {
	switch v := node.(type) {
	case []any:
		for _, n := range v {
			result = selectorNames(n, result)
		}
	case map[string]any:
		kind, _ := v[constant.NodeTypeKey].(string)
		name, _ := v[constant.NodeNameKey].(string)

		if name != "" &&
			(kind == constant.VectorSelector || kind == constant.MatrixSelector) {
			result = append(result, name)
		}

		for _, n := range v {
			result = selectorNames(n, result)
		}
	}

	return result
}
