package state_tree

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/state_reader"
	"strings"
)

func (t *Tree) readState(
	name string,
	initFile bool,
	text string,
) {
	template := t.parsedTemplate(name, text)

	if template == nil {
		return
	}

	edges := state_reader.New().Read(template)
	t.templates[name] = template
	t.edges[name] = edges

	for _, d := range edges {
		switch d.Kind {
		case constant.EdgeKindState:
			t.declarations = append(t.declarations, d)
		case constant.EdgeKindInclude:
			target := resolveInclude(name, initFile, d.Target)
			t.addInclude(name, target)
			t.addLink(name, d, target)
		case constant.EdgeKindRequisite:
			if d.Module == constant.SlsModule {
				t.addInclude(name, d.Target)
				t.addLink(name, d, d.Target)

				continue
			}

			t.requisites[name] = append(t.requisites[name], d)
		case constant.EdgeKindTemplate:
			t.addReference(name, d.Target)

			if strings.HasSuffix(d.Target, constant.StateExtension) {
				t.addInclude(name, stateName(d.Target))
				t.addLink(name, d, stateName(d.Target))
			}
		case constant.EdgeKindFile:
			t.addReference(name, d.Target)
			t.served[name] = append(t.served[name], d.Target)
		}
	}
}
