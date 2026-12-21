package profile

import (
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/profile/completion"
)

func NewResult(
	always []memory_record.Memory,
	index []memory_record.MemorySummary,
	relevant []memory_record.SearchResult,
	impressions []memory_record.Impression,
	completions []*completion.Completion,
) *Result {
	result := &Result{
		Always:      always,
		Index:       index,
		Relevant:    relevant,
		Impressions: impressions,
		Completions: completions,
	}

	return result
}
