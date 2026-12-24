package face_tester

import (
	"github.com/funtimecoding/soil/pkg/errors"
	goModConstant "github.com/funtimecoding/soil/pkg/go_mod/constant"
	"github.com/funtimecoding/soil/pkg/lint/face"
	"github.com/funtimecoding/soil/pkg/source/build_tag"
	"github.com/funtimecoding/soil/pkg/source/index"
	"github.com/funtimecoding/soil/pkg/source/resolve"
	"github.com/funtimecoding/soil/pkg/source/resolve/option"
	"github.com/funtimecoding/soil/pkg/source/unit/kind_tester"
	"github.com/funtimecoding/soil/pkg/vfs/warm_forest"
	"go/types"
	"os"
	"testing"
)

func New(t *testing.T) *Tester {
	t.Helper()
	directory := kind_tester.New(t).ImporterModule()
	o := option.New(directory, build_tag.Discover(os.DirFS(directory)))
	o.Strict = true
	result, _, e := resolve.Load(o, goModConstant.AllPackages)
	errors.Panic(e)
	loaded := resolve.PreferTestVariants(result)
	var model *types.Named

	for _, p := range loaded {
		if o := p.Types.Scope().Lookup("Model"); o != nil {
			model = o.Type().(*types.Named)
		}
	}

	if model == nil {
		t.Fatalf("fixture module declares no Model")
	}

	return &Tester{
		Loaded: loaded,
		Workspace: index.New(
			t.TempDir(),
			warm_forest.New(),
			directory,
			index.WithKinds(face.Kind()),
		),
		model: model,
		t:     t,
	}
}
