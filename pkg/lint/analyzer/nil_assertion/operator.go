package nil_assertion

import (
	"github.com/funtimecoding/soil/pkg/lint/constant"
	"go/token"
)

func operator(name string) token.Token {
	if name == constant.AssertNil || name == constant.AssertFatalOnError {
		return token.EQL
	}

	return token.NEQ
}
