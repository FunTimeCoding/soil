package option

type Build struct {
	Name            string
	MainPath        string
	Output          string
	BuildTags       string
	Module          string
	Version         string
	Directory       string
	WorkDirectory   string
	Home            string
	CopyToBin       bool
	Native          bool
	OperatingSystem string
	Architecture    string
	Targets         []string
}
