package log_check

import (
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/prometheus/loki/message"
	"maps"
	"slices"
)

func namespaces(v []*message.Message) []string {
	seen := map[string]bool{}

	for _, m := range v {
		if n := m.Labels[prometheusConstant.NamespaceLabel]; n != "" {
			seen[n] = true
		}
	}

	return slices.Sorted(maps.Keys(seen))
}
