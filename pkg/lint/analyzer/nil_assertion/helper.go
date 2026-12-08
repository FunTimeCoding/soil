package nil_assertion

import (
	"github.com/funtimecoding/soil/pkg/lint/constant"
	"go/token"
)

func helper(
	errorValue bool,
	op token.Token,
) string {
	if errorValue {
		if op == token.EQL {
			return constant.AssertFatalOnError
		}

		return constant.AssertError
	}

	if op == token.EQL {
		return constant.AssertNil
	}

	return constant.AssertNotNil
}
