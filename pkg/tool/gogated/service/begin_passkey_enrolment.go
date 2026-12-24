package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
)

func (s *Service) BeginPasskeyEnrolment(
	x context.Context,
	userIdentifier string,
) (*protocol.CredentialCreation, string, error) {
	u, e := s.enrollingUser(x, userIdentifier)

	if e != nil {
		return nil, "", e
	}

	creation, session, f := s.webAuthn.BeginRegistration(
		u,
		webauthn.WithAuthenticatorSelection(
			protocol.AuthenticatorSelection{
				RequireResidentKey: new(true),
				ResidentKey:        protocol.ResidentKeyRequirementRequired,
				UserVerification:   protocol.VerificationRequired,
			},
		),
		webauthn.WithExclusions(
			webauthn.Credentials(u.WebAuthnCredentials()).CredentialDescriptors(),
		),
		webauthn.WithExtensions(webauthn.WithExtensionCredProps()),
	)

	if f != nil {
		return nil, "", f
	}

	enrolment, g := s.store.CreatePasskeyEnrolment(
		x,
		userIdentifier,
		string(notation.Marshal(session)),
	)

	if g != nil {
		return nil, "", g
	}

	return creation, enrolment, nil
}
