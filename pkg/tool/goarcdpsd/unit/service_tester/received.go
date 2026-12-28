package service_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"slices"
	"strings"
)

func (o *Tester) Received() string {
	o.t.Helper()
	files, e := o.Raid.GetLogFiles(o.t.Context())
	assert.NoError(o.t, e)
	var result []string

	for _, f := range files {
		result = append(result, f.Name)
	}

	slices.Sort(result)

	return strings.Join(result, " ")
}
