package prometheus

import (
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/prometheus/types/selector"
)

func treeSelectors(
	node any,
	result []*selector.Selector,
) []*selector.Selector {
	switch v := node.(type) {
	case []any:
		for _, n := range v {
			result = treeSelectors(n, result)
		}
	case map[string]any:
		kind, _ := v[constant.NodeTypeKey].(string)
		name, _ := v[constant.NodeNameKey].(string)

		if name != "" &&
			(kind == constant.VectorSelector || kind == constant.MatrixSelector) {
			var s selector.Selector

			if notation.DecodeBytes(notation.Marshal(v), &s) == nil {
				result = append(result, &s)
			}
		}

		for _, n := range v {
			result = treeSelectors(n, result)
		}
	}

	return result
}
