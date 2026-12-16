package gosource

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gosource/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/generated/client"
	"strconv"
)

func DiffLines(r client.DiffResponse) []string {
	counts := []string{constant.CountsLabel}

	for _, c := range r.Counts {
		counts = append(counts, c.Class, strconv.Itoa(c.Count))
	}

	result := []string{join.Space(counts...)}

	for _, m := range r.Modules {
		target := m.Target

		if target == "" {
			target = constant.StagedLabel
		}

		result = append(
			result,
			join.Space(constant.ModuleLabel, m.Name, m.Source, target),
		)
	}

	for _, file := range r.SourceUnparsed {
		result = append(
			result,
			join.Space(constant.UnparsedLabel, constant.SourceSide, file),
		)
	}

	for _, file := range r.TargetUnparsed {
		result = append(
			result,
			join.Space(constant.UnparsedLabel, constant.TargetSide, file),
		)
	}

	for _, e := range r.Entries {
		result = append(result, entryLine(e))

		if e.Text == nil {
			continue
		}

		for _, l := range *e.Text {
			result = append(result, join.Empty(constant.TextIndent, l))
		}
	}

	return result
}
