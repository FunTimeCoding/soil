package path_reference

func New(
	identifier int64,
	name string,
	path string,
	tags []string,
) *Reference {
	return &Reference{
		Identifier: identifier,
		Name:       name,
		Path:       path,
		Tags:       tags,
	}
}
