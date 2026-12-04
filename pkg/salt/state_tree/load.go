package state_tree

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/system"
	"slices"
	"strings"
)

func (t *Tree) load() {
	for _, d := range slices.Backward(t.directories) {
		t.loadRoot(d)
	}

	for name, relative := range t.states {
		initFile := strings.HasSuffix(
			relative,
			join.Empty("/", constant.InitName, constant.StateExtension),
		)
		text := string(system.MustReadBytesUnsafe(t.files[relative]))
		t.readState(name, initFile, text)
	}

	if path, exists := t.files[constant.TopFile]; exists {
		t.readTop(string(system.MustReadBytesUnsafe(path)))
	}
}
