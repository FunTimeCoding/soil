package service

import (
	"cmp"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
	"slices"
)

func tagCounts(counts map[string]int) []*memory_record.TagCount {
	result := make([]*memory_record.TagCount, 0, len(counts))

	for tag, count := range counts {
		result = append(result, memory_record.NewTagCount(tag, count))
	}

	slices.SortFunc(
		result,
		func(
			a *memory_record.TagCount,
			b *memory_record.TagCount,
		) int {
			return cmp.Or(
				cmp.Compare(b.Count, a.Count),
				cmp.Compare(a.Tag, b.Tag),
			)
		},
	)

	return result
}
