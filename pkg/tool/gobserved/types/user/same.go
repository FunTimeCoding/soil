package user

func (u *User) Same(o *User) bool {
	return u.Kind == o.Kind && u.Name == o.Name && u.Instance == o.Instance
}
