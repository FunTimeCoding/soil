package response

import "github.com/funtimecoding/soil/pkg/tool/gomemoryd/store/record"

func NewMemoryDetail(
	memory record.Memory,
	related []record.Related,
	history []record.Version,
) *MemoryDetail {
	return &MemoryDetail{Memory: memory, Related: related, History: history}
}
