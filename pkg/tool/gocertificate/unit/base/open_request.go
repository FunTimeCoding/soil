package base

import "github.com/funtimecoding/soil/pkg/assert"

func (o *Tester) OpenRequest() {
	o.t.Helper()
	_, failure, code := o.Run(
		"",
		"request",
		"cluster",
		"--common-name",
		"Example Issuing CA",
		"--domain",
		"service.example.org",
	)
	assert.String(o.t, "", failure)
	assert.Integer(o.t, 0, code)
}
