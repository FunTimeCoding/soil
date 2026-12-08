package example

type Thing struct {
	Name string
}

type Body struct {
	Length int
}

type Response struct {
	Body *Body
}

type Failure struct{}

func (f *Failure) Error() string {
	return "failure"
}

type Wrapper interface {
	error
	Unwrap() error
}

func passAlong(p *Thing) bool {
	return p != nil
}
