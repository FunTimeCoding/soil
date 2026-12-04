package jinja_tester

import "github.com/funtimecoding/soil/pkg/salt/types/expression"

func shapes(list []*expression.Expression) []string {
	result := []string{}

	for _, e := range list {
		result = append(result, shape(e))
	}

	return result
}
