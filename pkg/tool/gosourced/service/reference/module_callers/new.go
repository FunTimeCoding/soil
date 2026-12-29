package module_callers

import "go/types"

func New(
	module string,
	declares bool,
	subject *types.Named,
) *Callers {
	return &Callers{Module: module, Declares: declares, Subject: subject}
}
