package profile_domain

func New(
	name string,
	parent string,
	cookies int,
	keepingEntry string,
) *Domain {
	return &Domain{
		Name:         name,
		Parent:       parent,
		Cookies:      cookies,
		KeepingEntry: keepingEntry,
	}
}
