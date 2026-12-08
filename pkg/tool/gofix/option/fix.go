package option

import (
	"github.com/funtimecoding/soil/pkg/source/index"
	"github.com/funtimecoding/soil/pkg/source/types/load_source"
	"github.com/funtimecoding/soil/pkg/vfs/layer"
	"go/token"
	"golang.org/x/tools/go/packages"
)

type Fix struct {
	Root         string
	Patterns     []string
	Scopes       []string
	Diff         bool
	Full         bool
	Ours         []string
	Index        string
	Replacing    []string
	Reported     map[string]bool
	Snapshot     *index.Snapshot
	Loaded       []*packages.Package
	FileSet      *token.FileSet
	Source       *load_source.Source
	Layer        *layer.Layer
	BeforeCommit func()
}
