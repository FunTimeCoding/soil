package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/passkey"
	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"time"
)

func (s *Service) FinishPasskeyEnrolment(
	x context.Context,
	userIdentifier string,
	enrolment string,
	name string,
	response []byte,
) (*passkey.Passkey, error) {
	stored, e := s.store.TakePasskeyEnrolment(x, enrolment, userIdentifier)

	if e != nil {
		return nil, e
	}

	if stored == "" {
		return nil, validation.New(constant.PasskeyEnrolmentGone)
	}

	var session webauthn.SessionData
	notation.MustDecode(stored, &session, false)
	u, f := s.enrollingUser(x, userIdentifier)

	if f != nil {
		return nil, f
	}

	parsed, g := protocol.ParseCredentialCreationResponseBytes(response)

	if g != nil {
		return nil, validation.New(constant.PasskeyEnrolmentRejected)
	}

	c, h := s.webAuthn.CreateCredential(u, session, parsed)

	if h != nil {
		return nil, validation.New(constant.PasskeyEnrolmentRejected)
	}

	result := passkey.New(
		c,
		s.webAuthn.Config.RPID,
		userIdentifier,
		passkeyName(name),
		time.Now(),
	)

	if i := s.store.CreatePasskey(x, result); i != nil {
		return nil, i
	}

	return result, nil
}
