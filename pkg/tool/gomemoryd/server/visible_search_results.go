package server

import "github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"

func (s *Server) visibleSearchResults(
	results []memory_record.SearchResult,
) []memory_record.SearchResult {
	result := make([]memory_record.SearchResult, 0, len(results))

	for _, r := range results {
		if s.skipHidden(r.Tags) {
			continue
		}

		result = append(result, r)
	}

	return result
}
