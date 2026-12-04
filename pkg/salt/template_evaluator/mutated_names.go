package template_evaluator

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
	"slices"
)

func mutatedNames(x *expression.Expression) []string {
	if x == nil {
		return nil
	}

	var result []string

	if x.Kind == constant.ExpressionKindCall {
		callee := x.Operands[0]

		if callee.Kind == constant.ExpressionKindGetattr &&
			slices.Contains(constant.MutatingMethods, callee.Name) {
			object := callee.Operands[0]

			for object.Kind == constant.ExpressionKindGetattr ||
				object.Kind == constant.ExpressionKindGetitem {
				object = object.Operands[0]
			}

			if object.Kind == constant.ExpressionKindName {
				result = append(result, object.Name)
			}
		}
	}

	for _, o := range x.Operands {
		result = append(result, mutatedNames(o)...)
	}

	for _, o := range x.Keywords {
		result = append(result, mutatedNames(o)...)
	}

	return result
}
