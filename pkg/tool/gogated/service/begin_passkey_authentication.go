package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
)

func (s *Service) BeginPasskeyAuthentication(
	x context.Context,
	loginSession string,
	mediation protocol.CredentialMediationRequirement,
) (*protocol.CredentialAssertion, error) {
	row, e := s.store.GetLoginSession(x, loginSession)

	if e != nil {
		return nil, e
	}

	if row == nil {
		return nil, not_found.Format(constant.LoginSessionGone)
	}

	assertion, session, f := s.webAuthn.BeginDiscoverableMediatedLogin(
		mediation,
		webauthn.WithUserVerification(protocol.VerificationRequired),
	)

	if f != nil {
		return nil, f
	}

	if g := s.store.SetPasskeyChallenge(
		x,
		loginSession,
		string(notation.Marshal(session)),
	); g != nil {
		return nil, g
	}

	return assertion, nil
}
