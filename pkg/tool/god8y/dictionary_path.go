package god8y

import (
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/text/dictionary"
)

func dictionaryPath(
	directory string,
	t *terminal.Terminal,
) string {
	result, e := dictionary.ResolvePath(directory)

	if e != nil {
		t.Exitf("%s\n", e)
	}

	return result
}
