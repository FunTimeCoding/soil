package service

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/web"
	"github.com/go-webauthn/webauthn/webauthn"
)

func webAuthn(issuer string) *webauthn.WebAuthn {
	result, e := webauthn.New(
		&webauthn.Config{
			RPID:          web.ParseLocator(issuer).Hostname(),
			RPDisplayName: constant.PasskeyDisplayName,
			RPOrigins:     []string{issuer},
		},
	)
	errors.PanicOnError(e)

	return result
}
