package root_context_tester

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/root_context"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/testutil"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"go/token"
	"golang.org/x/tools/go/packages"
	"testing"
)

func Check(t *testing.T) *output.Results {
	t.Helper()
	directory := testutil.PrepareTestPackage(t, "testdata/src/example")
	loaded, e := packages.Load(
		&packages.Config{
			Mode: packages.LoadSyntax | packages.NeedModule,
			Fset: token.NewFileSet(),
			Dir:  directory,
		},
		"./...",
	)

	if e != nil {
		t.Fatalf("load: %s", e)
	}

	results := output.NewResults(fmt.Sprintf("%s/", directory))

	for _, p := range loaded {
		if len(p.Errors) > 0 {
			t.Fatalf("package errors: %v", p.Errors)
		}

		root_context.Check(p, results)
	}

	return results
}
