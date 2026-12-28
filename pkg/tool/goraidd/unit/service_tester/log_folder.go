package service_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"os"
)

func (o *Tester) LogFolder() []string {
	o.t.Helper()
	entries, e := os.ReadDir(o.Logs)
	assert.NoError(o.t, e)
	var result []string

	for _, n := range entries {
		result = append(result, n.Name())
	}

	return result
}
