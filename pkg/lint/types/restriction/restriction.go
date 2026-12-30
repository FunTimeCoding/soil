package restriction

type Restriction struct {
	Package         string
	Receiver        string
	Symbol          string
	AllowedPackages []string
	Message         string
	Underlying      bool
}
