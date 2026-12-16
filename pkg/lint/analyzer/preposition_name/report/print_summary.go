package report

import (
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/lint/constant"
	"github.com/funtimecoding/soil/pkg/lint/types/preposition_finding"
)

func printSummary(v []*preposition_finding.Finding) {
	words := map[string]int{}
	kinds := map[string]int{}
	scopes := map[string]int{}
	areas := map[string]int{}

	for _, f := range v {
		words[f.Word]++
		kinds[string(f.Kind)]++
		scopes[string(f.Scope)]++
		areas[area(f.Path)]++
	}

	console.Format("%d names carry a preposition\n", len(v))
	printTally("By word", words, 0)
	printTally("By kind", kinds, 0)
	printTally("By scope", scopes, 0)
	printTally("By area", areas, constant.AreaTallyLimit)
}
