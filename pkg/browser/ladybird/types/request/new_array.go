package request

import "github.com/funtimecoding/soil/pkg/browser/constant"

func NewArray(values ...any) *Array {
	return &Array{Type: constant.LadybirdArrayValue, Value: values}
}
