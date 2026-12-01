package digest

func New(
	user string,
	password string,
) *Digest {
	return &Digest{user: user, password: password}
}
