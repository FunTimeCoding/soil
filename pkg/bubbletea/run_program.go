package bubbletea

import (
	"charm.land/bubbletea/v2"
	"github.com/funtimecoding/soil/pkg/errors"
)

func RunProgram(p *tea.Program) {
	_, e := p.Run()

	if errors.Is(e, tea.ErrProgramKilled) && !errors.Is(e, tea.ErrProgramPanic) {
		return
	}

	errors.Panic(e)
}
