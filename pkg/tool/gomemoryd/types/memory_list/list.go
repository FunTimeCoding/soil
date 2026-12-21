package memory_list

import "github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"

type List struct {
	Memories []memory_record.MemorySummary
	Total    int
	Page     int
	Limit    int
	Scopes   []string
	Type     string
	Tag      string
	Scope    string
}
