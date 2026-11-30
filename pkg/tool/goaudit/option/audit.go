package option

type Audit struct {
	Roots         []string
	WorkDirectory string
	Table         bool
	Web           bool
	Daemon        bool
}
