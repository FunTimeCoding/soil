package result

import "github.com/funtimecoding/soil/pkg/tool/gosourced/types/result/references"

type Callers struct {
	Package  string
	Type     string
	Embeds   []string
	Methods  []*CalledMethod
	Uncalled []string
	Unloaded []*references.Unloaded
}
