package request

type Logs struct {
	Name       string
	Namespace  string
	Container  string
	Tail       int
	MaximumAge string
	Previous   bool
	Timestamps bool
}
