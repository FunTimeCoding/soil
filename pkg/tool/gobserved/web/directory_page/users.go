package directory_page

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/metric"
	"github.com/funtimecoding/soil/pkg/web/component/chip"
	"maragu.dev/gomponents"
)

func (p *Page) users(m *metric.Metric) gomponents.Node {
	var result []gomponents.Node

	for _, u := range m.Users {
		name := u.Name

		if p.namedGrafana && u.Instance != "" {
			name = join.Slash([]string{u.Instance, u.Name})
		}

		result = append(result, chip.New(join.Space(u.Kind, name)).Node())
	}

	return gomponents.Group(result)
}
