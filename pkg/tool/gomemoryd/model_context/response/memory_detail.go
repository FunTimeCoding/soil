package response

import "github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"

type MemoryDetail struct {
	memory_record.Memory
	Related []memory_record.Related `json:"related,omitempty"`
	History []memory_record.Version `json:"history,omitempty"`
}
