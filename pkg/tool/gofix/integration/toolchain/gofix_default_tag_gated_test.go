package toolchain

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/testutil"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/tool/gofix/integration/module_tester"
	"path/filepath"
	"testing"
)

func TestDefaultFixesTagGatedFile(t *testing.T) {
	m := module_tester.New(t)
	directory := m.TagGated()
	m.RunDefault(
		m.Options(directory, false, false, "./..."),
		output.NewResultsWithDirectory(directory),
	)
	assert.String(
		t,
		"//go:build echo\n\npackage errs\n\nimport \"fmt\"\n\nfunc Gated() {\n\te := fmt.Errorf(\"gated\")\n\t_ = e\n}\n",
		testutil.ReadFile(
			t,
			filepath.Join(directory, "pkg", "errs", "gated.go"),
		),
	)
}
