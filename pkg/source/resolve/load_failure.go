package resolve

import (
	"github.com/funtimecoding/soil/pkg/errors/load_failure"
	"golang.org/x/tools/go/packages"
)

func LoadFailure(
	p *packages.Package,
	cause error,
) *load_failure.LoadFailureError {
	return load_failure.New(p.PkgPath, cause, touched(p))
}
