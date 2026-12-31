package base

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/strings/join"
)

func (o *Tester) AssertSecret(
	input string,
	secret string,
	reason string,
) {
	o.t.Helper()
	o.Asked.Reset()
	output, failure, code := o.Run(input, "sign")
	assert.Integer(o.t, 1, code)
	assert.StringContains(o.t, reason, failure)
	said := join.Empty(output, failure, o.Asked.String())

	for i := 0; i+12 <= len(secret); i += 4 {
		assert.StringNotContains(o.t, secret[i:i+12], said)
	}
}
