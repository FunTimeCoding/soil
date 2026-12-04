package value

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"maps"
	"slices"
	"strings"
)

func (v *Value) String() string {
	switch v.Kind {
	case constant.ValueKindUndefined:
		return "undefined"
	case constant.ValueKindFailed:
		return "fails"
	case constant.ValueKindUnknown:
		return "unknown"
	case constant.ValueKindString:
		return quotedText(v.Text)
	case constant.ValueKindList:
		var parts []string

		for _, item := range v.Items {
			parts = append(parts, item.String())
		}

		return join.Empty(
			constant.BracketOpen,
			strings.Join(parts, ", "),
			constant.BracketClose,
		)
	case constant.ValueKindDictionary:
		var parts []string

		for _, key := range slices.Sorted(maps.Keys(v.Entries)) {
			parts = append(
				parts,
				join.Empty(quotedText(key), ": ", v.Entries[key].String()),
			)
		}

		return join.Empty(
			constant.BraceOpen,
			strings.Join(parts, ", "),
			constant.BraceClose,
		)
	}

	text, _ := v.Printed()

	return text
}
