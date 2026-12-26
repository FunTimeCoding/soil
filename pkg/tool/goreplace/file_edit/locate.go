package file_edit

import (
	"github.com/funtimecoding/soil/pkg/text/literal_edit/block"
	"github.com/funtimecoding/soil/pkg/text/literal_edit/match"
	"os"
)

func (e *Edit) Locate() []string {
	blocks, f := block.Parse(e.Input)

	if f != nil {
		return []string{f.Error()}
	}

	b, g := os.ReadFile(e.Path)

	if g != nil {
		return []string{g.Error()}
	}

	e.content = string(b)
	matches, failures := match.Locate(e.content, blocks)
	e.matches = matches

	return failures
}
