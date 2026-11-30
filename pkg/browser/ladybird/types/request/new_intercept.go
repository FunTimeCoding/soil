package request

import "github.com/funtimecoding/soil/pkg/browser/constant"

func NewIntercept(context string) *Intercept {
	return &Intercept{
		Phases:   []string{constant.LadybirdBeforeRequestPhase},
		Contexts: []string{context},
	}
}
