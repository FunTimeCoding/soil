package report

import (
	"github.com/funtimecoding/soil/pkg/lint/analyzer/preposition_name"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/preposition_name/report/option"
	"github.com/funtimecoding/soil/pkg/lint/types/preposition_finding"
	"go/token"
	"path/filepath"
	"sort"
)

func collect(o *option.Report) ([]*preposition_finding.Finding, []string, error) {
	loaded, faces, failed, e := load(o.Root)

	if e != nil {
		return nil, nil, e
	}

	counts := preposition_name.References(loaded)
	seen := map[token.Position]bool{}
	var result []*preposition_finding.Finding

	for _, p := range loaded {
		for _, f := range preposition_name.Findings(p, faces) {
			at := f.Position()

			if seen[at] || !matches(f, o) {
				continue
			}

			seen[at] = true
			f.References = counts[at]

			if relative, g := filepath.Rel(o.Root, f.Path); g == nil {
				f.Path = filepath.ToSlash(relative)
			}

			if selects(o.Paths, f.Path) {
				result = append(result, f)
			}
		}
	}

	sort.Slice(
		result,
		func(
			i int,
			j int,
		) bool {
			if result[i].Path != result[j].Path {
				return result[i].Path < result[j].Path
			}

			return result[i].Line < result[j].Line
		},
	)

	return result, failed, nil
}
