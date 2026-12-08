package lint_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/testutil"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/value_return"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/source/resolve"
	"github.com/funtimecoding/soil/pkg/source/resolve/option"
	"github.com/funtimecoding/soil/pkg/source/types/load_source"
	"os"
	"path/filepath"
	"strings"
)

func (o *Tester) ShiftedValueReturn(pattern string) *output.Results {
	o.t.Helper()
	directory := testutil.PrepareTestPackage(o.t, "testdata/src/example")
	marked := filepath.Join(directory, "inner", "marked.go")
	disk, e := os.ReadFile(marked)
	assert.FatalOnError(o.t, e)
	l := option.New(directory, nil)
	l.Overlay = map[string][]byte{
		marked: []byte(
			strings.Replace(
				string(disk),
				"package inner\n",
				"package inner\n\n// shifted\n",
				1,
			),
		),
	}
	loaded, _, f := resolve.Load(l, pattern)
	assert.FatalOnError(o.t, f)
	s := load_source.New(l.Overlay, loaded...)
	results := output.NewResultsWithDirectory(directory)

	for _, p := range resolve.PreferTestVariants(loaded) {
		if p.Name == "example" {
			value_return.Check(p, results, s)
		}
	}

	return results
}
