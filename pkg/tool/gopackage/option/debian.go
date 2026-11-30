package option

type Debian struct {
	Executable     string
	PackageVersion string
	MaintainerName string
	MaintainerMail string
	SystemdUnit    bool
	UpgradeMode    string
}
