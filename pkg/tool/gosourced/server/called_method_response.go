package server

import (
	"github.com/funtimecoding/soil/pkg/tool/gosourced/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/result"
)

func calledMethodResponse(m *result.CalledMethod) server.CalledMethod {
	callers := make([]server.ModuleCaller, 0, len(m.Callers))

	for _, c := range m.Callers {
		callers = append(
			callers,
			server.ModuleCaller{
				Module:   c.Module,
				Kind:     c.Kind,
				Package:  c.Package,
				Function: c.Function,
				Count:    c.Count,
			},
		)
	}

	r := server.CalledMethod{Name: m.Name, Total: m.Total, Callers: callers}

	if m.Undeclared {
		r.Undeclared = new(true)
	}

	return r
}
