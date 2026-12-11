package directory

import (
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/target"
	"strings"
)

func (d *Directory) Matching(query string) *Directory {
	terms := strings.Fields(strings.ToLower(query))

	if len(terms) == 0 {
		return d
	}

	var result []*target.Target

	for _, t := range d.Targets {
		if v := t.Matching(terms); v != nil {
			result = append(result, v)
		}
	}

	return New(result, d.Unresolved)
}
