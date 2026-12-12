package log_convert

import (
	"github.com/funtimecoding/soil/pkg/prometheus/loki/message"
	"sort"
)

func LogResult(
	v []*message.Message,
	limit int,
) *SlimLogResult {
	sort.SliceStable(
		v,
		func(i, j int) bool { return v[i].Time.After(v[j].Time) },
	)
	result := &SlimLogResult{
		Entries: []*SlimEntry{},
		Limited: limit > 0 && len(v) >= limit,
	}

	for _, m := range v {
		result.Entries = append(result.Entries, Entry(m))
	}

	return result
}
