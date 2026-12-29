package module_callers

import (
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/caller_count"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/result/references"
	"go/types"
)

type Callers struct {
	Module   string
	Declares bool
	Subject  *types.Named
	Counts   map[string]map[caller_count.Key]int
	Unloaded []*references.Unloaded
}
