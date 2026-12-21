package memory_view

import "github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"

func New(m *memory_record.Memory) *View {
	return &View{Memory: m}
}
