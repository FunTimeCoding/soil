package response

import (
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
)

func NewSlimMemoryDetail(
	slimMemory convert.SlimMemory,
	related []memory_record.Related,
	history []memory_record.Version,
) *SlimMemoryDetail {
	return &SlimMemoryDetail{
		SlimMemory: slimMemory,
		Related:    related,
		History:    history,
	}
}
