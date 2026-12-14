package flow_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/go-jose/go-jose/v4"
)

func (o *Tester) TokenKeyIdentifier(token string) string {
	o.t.Helper()
	signed, e := jose.ParseSignedCompact(
		token,
		[]jose.SignatureAlgorithm{jose.RS256},
	)
	assert.FatalOnError(o.t, e)

	return signed.Signatures[0].Header.KeyID
}
