package unclosed_resource

import (
	"github.com/funtimecoding/soil/pkg/lint/fact"
	"go/ast"
	"golang.org/x/tools/go/packages"
)

func reachedReleases(
	p *packages.Package,
	methods map[string]*ast.FuncDecl,
	start string,
) []fact.Release {
	result := []fact.Release{}
	visited := make(map[string]bool)
	queue := []string{start}

	for len(queue) > 0 {
		name := queue[0]
		queue = queue[1:]
		f, okay := methods[name]

		if !okay || visited[name] {
			continue
		}

		visited[name] = true
		r := receiver(p, f)

		if r == nil {
			continue
		}

		queue = append(queue, receiverCalls(p, f)...)
		result = append(result, variableReleases(p, f.Body, r)...)
	}

	return result
}
