package packager

type Packager struct {
	Directory        string
	ExecutablePath   string
	ExecutableName   string
	PackageVersion   string
	PackageName      string
	WorkDirectory    string
	ControlDirectory string
	ArchiveDirectory string
	OutputFile       string
}
