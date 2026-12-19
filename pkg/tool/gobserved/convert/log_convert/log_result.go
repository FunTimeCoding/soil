package log_convert

import (
	"github.com/funtimecoding/soil/pkg/prometheus/loki/message"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/server"
	"sort"
)

func LogResult(
	v []*message.Message,
	limit int,
) *server.LogResult {
	sort.SliceStable(
		v,
		func(i, j int) bool { return v[i].Time.After(v[j].Time) },
	)
	result := &server.LogResult{Entries: []server.LogEntry{}}

	if limit > 0 && len(v) >= limit {
		result.Limited = new(true)
	}

	for _, m := range v {
		result.Entries = append(result.Entries, Entry(m))
	}

	return result
}
