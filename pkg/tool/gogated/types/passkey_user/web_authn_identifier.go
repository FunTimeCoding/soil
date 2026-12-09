package passkey_user

func (u *User) WebAuthnID() []byte {
	return u.handle
}
