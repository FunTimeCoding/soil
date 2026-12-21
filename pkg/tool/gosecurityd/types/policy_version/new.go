package policy_version

func New(
	version string,
	priority int,
	origins []string,
) *Version {
	return &Version{Version: version, Priority: priority, Origins: origins}
}
