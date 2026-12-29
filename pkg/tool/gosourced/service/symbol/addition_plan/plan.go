package addition_plan

import (
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/addition"
	"go/token"
	"golang.org/x/tools/go/packages"
)

type Plan struct {
	All     []*packages.Package
	Set     *token.FileSet
	Targets []*addition.Target
	Calls   []*addition.Call
}
