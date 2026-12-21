package memory_view

import "github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"

type View struct {
	Memory  *memory_record.Memory
	History []memory_record.Version
	Related []memory_record.Related
}
