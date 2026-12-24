package option

import (
	"github.com/funtimecoding/soil/pkg/source/types/load_source"
	"go/token"
	"golang.org/x/tools/go/packages"
)

type Load struct {
	Directory    string
	Tags         []string
	Overlay      map[string][]byte
	Tests        bool
	Mode         packages.LoadMode
	Strict       bool
	TestVariants bool
	FileSet      *token.FileSet
	Source       *load_source.Source
	Workspace    string
}
