package bubbletea

import (
	"charm.land/bubbletea/v2"
	"context"
)

func Run(
	x context.Context,
	m tea.Model,
) {
	RunProgram(tea.NewProgram(m, tea.WithContext(x)))
}
