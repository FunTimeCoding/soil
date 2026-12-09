package passkey_user

func (u *User) WebAuthnName() string {
	return u.name
}
