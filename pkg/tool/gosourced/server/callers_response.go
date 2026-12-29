package server

import (
	"github.com/funtimecoding/soil/pkg/tool/gosourced/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/result"
)

func callersResponse(c *result.Callers) server.Callers {
	methods := make([]server.CalledMethod, 0, len(c.Methods))

	for _, m := range c.Methods {
		methods = append(methods, calledMethodResponse(m))
	}

	unloaded := make([]server.UnloadedPackage, 0, len(c.Unloaded))

	for _, u := range c.Unloaded {
		unloaded = append(
			unloaded,
			server.UnloadedPackage{
				Module:  u.Module,
				Package: u.Package,
				Cause:   u.Cause,
			},
		)
	}

	return server.Callers{
		Package:  c.Package,
		Type:     c.Type,
		Embeds:   listed(c.Embeds),
		Methods:  methods,
		Uncalled: listed(c.Uncalled),
		Unloaded: unloaded,
	}
}
