package base

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"os"
)

func (t *Tester) WriteProcfile(content string) {
	errors.Panic(os.WriteFile(t.ProcfilePath, []byte(content), 0644))
}
