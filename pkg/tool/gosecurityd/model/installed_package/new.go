package installed_package

func New(
	name string,
	version string,
	source string,
	sourceVersion string,
	candidate string,
) *Package {
	return &Package{
		Name:          name,
		Version:       version,
		Source:        source,
		SourceVersion: sourceVersion,
		Candidate:     candidate,
	}
}
