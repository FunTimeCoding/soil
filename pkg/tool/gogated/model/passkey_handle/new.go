package passkey_handle

func New(
	userIdentifier string,
	domain string,
	handle []byte,
) *PasskeyHandle {
	return &PasskeyHandle{
		UserIdentifier: userIdentifier,
		Domain:         domain,
		Handle:         handle,
	}
}
