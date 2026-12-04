package state_tree

import "github.com/funtimecoding/soil/pkg/salt/types/render_coverage"

func failingSteps(
	states []string,
	c *render_coverage.Coverage,
) []string {
	var result []string

	for _, s := range states[:len(states)-1] {
		if c.Rendered[s] > 0 && len(c.Failing[s]) == c.Rendered[s] {
			result = append(result, s)
		}
	}

	return result
}
