package model_context_configuration

import (
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"maps"
	"slices"
)

func Find(
	c *Configuration,
	name string,
	lookup func(string) (string, bool),
) (*Server, error) {
	s, okay := c.Servers[name]

	if !okay || s == nil {
		return nil, not_found.Format(
			"no server %q in %s; the servers are: %s",
			name,
			constant.ModelContextConfigurationFile,
			join.CommaSpace(slices.Sorted(maps.Keys(c.Servers))),
		)
	}

	if s.Locator == "" {
		return nil, validation.New(
			"server %q has no url - it runs as a local command, and only an http server can be reached",
			name,
		)
	}

	result := &Server{
		Type:    s.Type,
		Locator: Expand(s.Locator, lookup),
		Headers: make(map[string]string, len(s.Headers)),
	}

	for k, v := range s.Headers {
		result.Headers[k] = Expand(v, lookup)
	}

	return result, nil
}
