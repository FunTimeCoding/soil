package panel

import "github.com/funtimecoding/soil/pkg/strings/join"

func (p *Panel) Title() string {
	return join.Empty(p.Stat, p.Table, p.Logs, p.Series)
}
