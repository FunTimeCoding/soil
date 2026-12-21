package response

import (
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
)

type SlimMemoryDetail struct {
	convert.SlimMemory
	Related []memory_record.Related `json:"related,omitempty"`
	History []memory_record.Version `json:"history,omitempty"`
}
