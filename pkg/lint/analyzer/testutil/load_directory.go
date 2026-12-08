package testutil

import (
	"fmt"
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/source/resolve"
	"github.com/funtimecoding/soil/pkg/source/resolve/option"
	"go/token"
	"golang.org/x/tools/go/packages"
	"testing"
)

func LoadDirectory(
	t *testing.T,
	directory string,
) (*packages.Package, *output.Results) {
	t.Helper()
	fileSet := token.NewFileSet()
	o := option.New(directory, nil)
	o.FileSet = fileSet
	loaded, _, e := resolve.Load(o, soil.CurrentDirectory)

	if e != nil {
		t.Fatalf("load: %s", e)
	}

	preferred := resolve.PreferTestVariants(loaded)

	if len(preferred) == 0 {
		t.Fatal("no packages loaded")
	}

	p := preferred[0]

	if len(p.Errors) > 0 {
		t.Fatalf("package errors: %v", p.Errors)
	}

	results := output.NewResultsWithDirectory(fmt.Sprintf("%s/", directory))
	t.Cleanup(func() { AssertPositioned(t, results) })

	return p, results
}
