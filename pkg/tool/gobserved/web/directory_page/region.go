package directory_page

import (
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/target"
	"maragu.dev/gomponents"
)

func (p *Page) Region() gomponents.Node {
	var ours []*target.Target
	var exporters []*target.Target

	for _, t := range p.directory.Targets {
		if t.Own || t.Favourite {
			ours = append(ours, t)
		} else {
			exporters = append(exporters, t)
		}
	}

	return gomponents.Group{
		p.section(constant.OursTitle, ours, true),
		p.section(constant.ExportersTitle, exporters, p.query != ""),
		p.unresolved(),
	}
}
