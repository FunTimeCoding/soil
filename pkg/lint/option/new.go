package option

import (
	"fmt"
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/git"
	gitConstant "github.com/funtimecoding/soil/pkg/git/constant"
	"github.com/funtimecoding/soil/pkg/lint/document_cache"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/strings/split"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/system/writer"
	"github.com/funtimecoding/soil/pkg/vfs/warm_forest"
	"os"
	"slices"
)

func New(
	raw string,
	verbose bool,
) *Lint {
	result := &Lint{
		Verbose:   verbose,
		Trace:     os.Stdout,
		Trees:     warm_forest.New(),
		Documents: document_cache.New(),
	}

	if raw != "" {
		result.Skips = append(result.Skips, split.Comma(raw)...)
	}

	for _, skip := range []string{
		gitConstant.Directory,
		systemConstant.IdeaPath,
		systemConstant.FixturePath,
		systemConstant.Temporary,
	} {
		skipDirectory := fmt.Sprintf("%s/", skip)

		if !slices.Contains(result.Skips, skipDirectory) {
			result.Skips = append(result.Skips, skipDirectory)
		}
	}

	if !slices.Contains(result.Skips, soil.GeneratedFile) {
		result.Skips = append(result.Skips, soil.GeneratedFile)
	}

	result.Skipped = git.PatternMatcher(git.ParseLines(result.Skips))

	if verbose {
		writer.Print(
			result.Trace,
			"Skips (%d): %s\n",
			len(result.Skips),
			join.Comma(result.Skips),
		)
	}

	return result
}
