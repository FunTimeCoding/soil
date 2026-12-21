package server

import "github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"

func (s *Server) visibleSummaries(
	summaries []memory_record.MemorySummary,
) []memory_record.MemorySummary {
	result := make([]memory_record.MemorySummary, 0, len(summaries))

	for _, m := range summaries {
		if s.skipHidden(m.Tags) {
			continue
		}

		result = append(result, m)
	}

	return result
}
