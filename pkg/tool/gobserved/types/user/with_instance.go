package user

func (u *User) WithInstance(instance string) *User {
	u.Instance = instance

	return u
}
