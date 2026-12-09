package passkey_user

func (u *User) WebAuthnDisplayName() string {
	return u.name
}
