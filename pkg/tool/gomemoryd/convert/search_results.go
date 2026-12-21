package convert

import "github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"

func SearchResults(results []memory_record.SearchResult) []*SlimSearchResult {
	result := make([]*SlimSearchResult, 0, len(results))

	for i := range results {
		result = append(result, SearchResult(&results[i]))
	}

	return result
}
