package lint

import (
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/lint/option"
	"github.com/funtimecoding/soil/pkg/system/writer"
	"strings"
)

func markupFiles(
	paths []string,
	o *option.Lint,
) []string {
	var result []string

	for _, p := range paths {
		if !InScope(o, p) {
			continue
		}

		if o.Skipped(p) {
			if o.Verbose {
				writer.Print(o.Trace, "Skip markup file: %s\n", p)
			}

			continue
		}

		if !strings.HasSuffix(p, soil.MarkupExtension) &&
			!strings.HasSuffix(p, soil.ShortMarkupExtension) {
			continue
		}

		if o.Verbose {
			writer.Print(o.Trace, "Select markup file: %s\n", p)
		}

		result = append(result, p)
	}

	return result
}
