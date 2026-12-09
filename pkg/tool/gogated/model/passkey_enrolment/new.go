package passkey_enrolment

func New(
	identifier string,
	userIdentifier string,
	challenge string,
) *PasskeyEnrolment {
	return &PasskeyEnrolment{
		Identifier:     identifier,
		UserIdentifier: userIdentifier,
		Challenge:      challenge,
	}
}
