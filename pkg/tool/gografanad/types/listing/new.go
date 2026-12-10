package listing

func New(
	identifier string,
	title string,
) *Listing {
	return &Listing{Identifier: identifier, Title: title}
}
