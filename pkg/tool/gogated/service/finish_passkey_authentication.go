package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/passkey"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/user"
	"github.com/funtimecoding/soil/pkg/tool/gogated/types/passkey_user"
	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"time"
)

func (s *Service) FinishPasskeyAuthentication(
	x context.Context,
	loginSession string,
	response []byte,
) (*user.User, error) {
	stored, e := s.store.TakePasskeyChallenge(x, loginSession)

	if e != nil || stored == "" {
		return nil, e
	}

	var session webauthn.SessionData
	notation.MustDecode(stored, &session, false)
	parsed, f := protocol.ParseCredentialRequestResponseBytes(response)

	if f != nil {
		return nil, nil
	}

	var owner *user.User
	var rows []*passkey.Passkey
	var failure error
	_, c, g := s.webAuthn.ValidatePasskeyLogin(
		func(_ []byte, handle []byte) (webauthn.User, error) {
			var h error
			owner, rows, h = s.passkeyAccount(x, handle)

			if h != nil {
				if !not_found.Is(h) {
					failure = h
				}

				return nil, h
			}

			return passkey_user.New(
				handle,
				owner.Mail,
				passkey.Credentials(rows),
			), nil
		},
		session,
		parsed,
	)

	if failure != nil {
		return nil, failure
	}

	if g != nil {
		return nil, nil
	}

	row := passkey.Matching(rows, c.ID)
	row.RecordUse(c, time.Now())

	if h := s.store.RecordPasskeyUse(x, row); h != nil {
		return nil, h
	}

	if c.Authenticator.CloneWarning {
		return nil, nil
	}

	return s.AllowedUser(x, owner.Identifier)
}
