package result

import "github.com/funtimecoding/soil/pkg/tool/gosourced/types/result/references"

type FileReferences struct {
	File     string                   `json:"file"`
	Symbols  []*references.References `json:"symbols"`
	Unloaded []*references.Unloaded   `json:"unloaded,omitempty"`
}
