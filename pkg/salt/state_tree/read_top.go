package state_tree

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/top_reader"
	"slices"
	"strings"
)

func (t *Tree) readTop(text string) {
	name := strings.TrimSuffix(constant.TopFile, constant.StateExtension)
	template := t.parsedTemplate(name, text)

	if template == nil {
		return
	}

	entries, e := top_reader.New().Read(template)

	if e != nil {
		t.unparsed[name] = e.Error()

		return
	}

	t.topTemplate = template

	for _, entry := range entries {
		entry.Live = slices.Contains(t.environments, entry.Environment)

		if !entry.Live {
			t.dead[entry.Environment] = true
		}

		t.entries = append(t.entries, entry)
	}
}
