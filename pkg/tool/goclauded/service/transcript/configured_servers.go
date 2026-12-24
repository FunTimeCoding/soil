package transcript

import "github.com/funtimecoding/soil/pkg/generative/model_context_configuration"

func configuredServers(root string) map[string]bool {
	result := map[string]bool{}
	c, e := model_context_configuration.Read(root)

	if e != nil {
		return result
	}

	for name := range c.Servers {
		result[name] = true
	}

	return result
}
