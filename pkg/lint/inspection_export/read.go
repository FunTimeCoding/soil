package inspection_export

import (
	"cmp"
	"encoding/xml"
	"github.com/funtimecoding/soil/pkg/lint"
	"github.com/funtimecoding/soil/pkg/lint/constant"
	"github.com/funtimecoding/soil/pkg/lint/inspection_export/finding"
	"github.com/funtimecoding/soil/pkg/lint/inspection_export/option"
	"github.com/funtimecoding/soil/pkg/lint/inspection_export/response"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

func Read(o *option.Inspection) ([]*finding.Finding, error) {
	d, e := declined(o.Root)

	if e != nil {
		return nil, e
	}

	entries, e := os.ReadDir(o.Export)

	if e != nil {
		return nil, e
	}

	generated := map[string]bool{}
	result := []*finding.Finding{}

	for _, v := range entries {
		if v.IsDir() || filepath.Ext(v.Name()) != constant.InspectionExtension {
			continue
		}

		b, f := os.ReadFile(filepath.Join(o.Export, v.Name()))

		if f != nil {
			return nil, f
		}

		var p response.Problems

		if g := xml.Unmarshal(b, &p); g != nil {
			return nil, g
		}

		for _, q := range p.Problems {
			path := strings.TrimPrefix(q.File, constant.InspectionProjectPrefix)

			if q.Class == nil ||
				len(o.Paths) > 0 && !lint.Covers(o.Paths, path) {
				continue
			}

			c, g := category(o.Root, path, q.Class.Identifier, d, generated)

			if g != nil {
				return nil, g
			}

			v := finding.New(path, q.Line, q.Class.Identifier)
			v.Severity = q.Class.Severity
			v.Description = plain(q.Description)
			v.Element = q.Element
			v.Category = c
			result = append(result, v)
		}
	}

	slices.SortFunc(
		result,
		func(a, b *finding.Finding) int {
			return cmp.Or(
				cmp.Compare(a.Path, b.Path),
				cmp.Compare(a.Line, b.Line),
			)
		},
	)

	return result, nil
}
