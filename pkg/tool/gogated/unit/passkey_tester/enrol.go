package passkey_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/passkey"
	"github.com/funtimecoding/soil/pkg/tool/gogated/unit/base"
	"github.com/funtimecoding/soil/pkg/web"
	"time"
)

func (t *Tester) Enrol(
	b *base.Server,
	userIdentifier string,
	identifier string,
) []byte {
	t.t.Helper()
	domain := web.ParseLocator(b.Issuer()).Hostname()
	handle, e := b.Store().EnsurePasskeyHandle(userIdentifier, domain)
	assert.FatalOnError(t.t, e)
	assert.FatalOnError(
		t.t,
		b.Store().CreatePasskey(
			passkey.New(
				t.Credential(identifier),
				domain,
				userIdentifier,
				identifier,
				time.Now(),
			),
		),
	)

	return handle
}
