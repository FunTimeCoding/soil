package time_machine_tester

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/assert"
	"os"
	"path/filepath"
)

func (t *Tester) Script(
	name string,
	body string,
) {
	t.t.Helper()
	assert.NoError(
		t.t,
		os.WriteFile(
			filepath.Join(t.directory, name),
			fmt.Appendf(nil, "#!/bin/sh\n%s\n", body),
			0o755,
		),
	)
}
