package struct_literal

import (
	"github.com/funtimecoding/soil/pkg/lint/analyzer/struct_literal"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/testutil"
	"github.com/funtimecoding/soil/pkg/source/types/load_source"
	"testing"
)

func TestBlocked(t *testing.T) {
	p, results := testutil.LoadTestPackage(t, "testdata/src/example")
	struct_literal.Check(p, results, load_source.New(nil, p))
	testutil.AssertBlocked(t, results, 3)
}
