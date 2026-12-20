package dump_program

func New(program ...string) *Program {
	return &Program{program: program}
}
