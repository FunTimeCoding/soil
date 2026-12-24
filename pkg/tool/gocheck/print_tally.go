package gocheck

import (
	"cmp"
	"fmt"
	lintConstant "github.com/funtimecoding/soil/pkg/lint/constant"
	"github.com/funtimecoding/soil/pkg/lint/inspection_export/finding"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gocheck/constant"
	"maps"
	"slices"
)

func printTally(
	t *terminal.Terminal,
	findings []*finding.Finding,
) {
	tally := map[string]map[string]int{}
	total := map[string]int{}

	for _, f := range findings {
		if tally[f.Inspection] == nil {
			tally[f.Inspection] = map[string]int{}
		}

		tally[f.Inspection][f.Category]++
		total[f.Category]++
	}

	names := slices.SortedFunc(
		maps.Keys(tally),
		func(a, b string) int {
			return cmp.Or(
				cmp.Compare(
					tally[b][lintConstant.CategoryOpen],
					tally[a][lintConstant.CategoryOpen],
				),
				cmp.Compare(a, b),
			)
		},
	)

	for _, n := range names {
		c := tally[n]
		t.Line(
			fmt.Sprintf(
				constant.InspectionTally,
				c[lintConstant.CategoryOpen],
				c[lintConstant.CategoryDeclined],
				c[lintConstant.CategoryGenerated],
				c[lintConstant.CategoryGone],
				n,
			),
		)
	}

	t.Line(
		fmt.Sprintf(
			constant.InspectionTotal,
			len(findings),
			total[lintConstant.CategoryOpen],
			total[lintConstant.CategoryDeclined],
			total[lintConstant.CategoryGenerated],
			total[lintConstant.CategoryGone],
		),
	)
}
