package response

import (
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/store/record"
)

func NewSlimMemoryDetail(
	slimMemory convert.SlimMemory,
	related []record.Related,
	history []record.Version,
) *SlimMemoryDetail {
	return &SlimMemoryDetail{
		SlimMemory: slimMemory,
		Related:    related,
		History:    history,
	}
}
