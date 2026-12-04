package guard_evaluator

import "github.com/funtimecoding/soil/pkg/salt/types/value"

func partialDictionary(
	known map[string]any,
	collected []string,
) *value.Value {
	result := value.FromAny(map[string]any{})

	for key, item := range known {
		result.Entries[key] = value.FromAny(item)
	}

	result.Partial = true
	result.Collected = collected

	return result
}
