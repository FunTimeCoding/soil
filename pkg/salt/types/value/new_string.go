package value

import "github.com/funtimecoding/soil/pkg/salt/constant"

func NewString(text string) *Value {
	return &Value{Kind: constant.ValueKindString, Text: text}
}
