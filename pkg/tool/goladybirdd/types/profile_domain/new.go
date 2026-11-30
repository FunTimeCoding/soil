package profile_domain

func New(
	name string,
	parent string,
	cookies int,
	keptBy string,
) *Domain {
	return &Domain{Name: name, Parent: parent, Cookies: cookies, KeptBy: keptBy}
}
