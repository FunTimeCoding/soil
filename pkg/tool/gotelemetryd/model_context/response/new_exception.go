package response

import "github.com/funtimecoding/soil/pkg/tool/gotelemetryd/types/exception"

func NewException(v *exception.Exception) *Exception {
	result := &Exception{Type: v.Type, Value: v.Value}

	for _, f := range v.Stack() {
		result.Stack = append(result.Stack, f.Text())
	}

	return result
}
