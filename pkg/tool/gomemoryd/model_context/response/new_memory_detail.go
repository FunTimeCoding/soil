package response

import "github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"

func NewMemoryDetail(
	memory memory_record.Memory,
	related []memory_record.Related,
	history []memory_record.Version,
) *MemoryDetail {
	return &MemoryDetail{Memory: memory, Related: related, History: history}
}
