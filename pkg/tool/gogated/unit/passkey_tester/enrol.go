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
	handle, e := b.Store().EnsurePasskeyHandle(
		t.t.Context(),
		userIdentifier,
		domain,
	)
	assert.NoError(t.t, e)
	assert.NoError(
		t.t,
		b.Store().CreatePasskey(
			t.t.Context(),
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
