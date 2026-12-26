package gomcp

import (
	"github.com/funtimecoding/soil/pkg/generative/model_context_configuration"
	"maps"
	"slices"
)

func remoteServers(directory string) ([]string, error) {
	c, e := model_context_configuration.Read(directory)

	if e != nil {
		return nil, e
	}

	var result []string

	for _, name := range slices.Sorted(maps.Keys(c.Servers)) {
		if s := c.Servers[name]; s != nil && s.Locator != "" {
			result = append(result, name)
		}
	}

	return result, nil
}
