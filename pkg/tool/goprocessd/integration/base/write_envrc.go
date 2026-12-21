package base

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"os"
)

func (t *Tester) WriteEnvrc(content string) {
	errors.Panic(os.WriteFile(t.EnvrcPath, []byte(content), 0755))
}
