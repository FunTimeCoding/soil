package restriction

type Restriction struct {
	Package         string
	Symbol          string
	AllowedPackages []string
	Message         string
	Underlying      bool
}
