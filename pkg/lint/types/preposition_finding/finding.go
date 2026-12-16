package preposition_finding

import "github.com/funtimecoding/soil/pkg/lint/constant"

type Finding struct {
	Name       string                   `json:"name"`
	Word       string                   `json:"word"`
	Kind       constant.DeclarationKind `json:"kind"`
	Scope      constant.CodeScope       `json:"scope"`
	Detail     string                   `json:"detail"`
	Exported   bool                     `json:"exported"`
	Path       string                   `json:"path"`
	Line       int                      `json:"line"`
	Column     int                      `json:"column"`
	References int                      `json:"references"`
}
