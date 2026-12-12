package known_users_fake

func New() *Fake {
	return &Fake{Known: map[string]string{}}
}
