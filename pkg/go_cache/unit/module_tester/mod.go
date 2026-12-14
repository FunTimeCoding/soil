package module_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	goModConstant "github.com/funtimecoding/soil/pkg/go_mod/constant"
	"os"
	"path/filepath"
)

func (t *Tester) Mod(content string) {
	t.t.Helper()
	assert.FatalOnError(
		t.t,
		os.WriteFile(
			filepath.Join(t.Root, goModConstant.ModFile),
			[]byte(content),
			0o644,
		),
	)
}
