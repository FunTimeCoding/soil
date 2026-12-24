package whitelist_tester

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/assert"
)

func (o *Tester) Domains() []string {
	o.t.Helper()
	domains, e := o.Service().ProfileDomains(o.t.Context())
	assert.NoError(o.t, e)
	result := []string{}

	for _, v := range domains {
		result = append(
			result,
			fmt.Sprintf(
				"%s|%s|%d|%s",
				v.Name,
				v.Parent,
				v.Cookies,
				v.KeepingEntry,
			),
		)
	}

	return result
}
