package convert

import "github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"

func SearchResult(r *memory_record.SearchResult) *SlimSearchResult {
	return &SlimSearchResult{
		Identifier:       r.Identifier,
		Name:             r.Name,
		Content:          r.Content,
		Description:      r.Description,
		Scope:            r.Scope,
		Tags:             r.Tags,
		Rank:             r.Rank,
		ParentIdentifier: r.ParentIdentifier,
		ParentName:       r.ParentName,
	}
}
