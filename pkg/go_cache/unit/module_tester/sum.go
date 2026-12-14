package module_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	goModConstant "github.com/funtimecoding/soil/pkg/go_mod/constant"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"os"
	"path/filepath"
	"strings"
)

func (t *Tester) Sum(line ...string) {
	t.t.Helper()
	assert.FatalOnError(
		t.t,
		os.WriteFile(
			filepath.Join(t.Root, goModConstant.SumFile),
			[]byte(strings.Join(line, stringsConstant.Unix)),
			0o644,
		),
	)
}
