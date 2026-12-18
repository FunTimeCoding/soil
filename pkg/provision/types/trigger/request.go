package trigger

type Request struct {
	Parameters map[string]any
	Update     bool
	Downstream bool
	Response   chan *Result
}
