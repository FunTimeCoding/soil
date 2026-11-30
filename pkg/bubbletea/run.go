package bubbletea

import "charm.land/bubbletea/v2"

func Run(m tea.Model) {
	RunProgram(tea.NewProgram(m))
}
