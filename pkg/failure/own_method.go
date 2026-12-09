package failure

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"github.com/funtimecoding/soil/pkg/runtime"
	"strings"
)

func (f *Failure) ownMethod(method any) string {
	result := runtime.MethodName(method)

	if !strings.HasPrefix(result, f.owner) {
		errors.PanicOnError(
			unexpected.Format("%s is not a method of %s", result, f.owner),
		)
	}

	return result
}
