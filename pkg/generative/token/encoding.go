package token

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/hupe1980/go-tiktoken"
)

func Encoding(model string) *tiktoken.Encoding {
	result, e := tiktoken.NewEncodingForModel(model)
	errors.Panic(e)

	return result
}
