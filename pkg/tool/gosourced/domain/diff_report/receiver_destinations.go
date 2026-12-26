package diff_report

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/entry"
	"slices"
	"strconv"
)

func receiverDestinations(pairs []*entry.Entry) map[string][]string {
	result := map[string][]string{}

	for _, p := range pairs {
		if p.Source.Receiver == "" || p.Target.Receiver == "" {
			continue
		}

		from := join.Empty(
			strconv.Quote(p.Source.Path),
			constant.ReferenceSeparator,
			p.Source.Receiver,
		)
		to := join.Empty(
			strconv.Quote(p.Target.Path),
			constant.ReferenceSeparator,
			p.Target.Receiver,
		)

		if !slices.Contains(result[from], to) {
			result[from] = append(result[from], to)
		}
	}

	return result
}
