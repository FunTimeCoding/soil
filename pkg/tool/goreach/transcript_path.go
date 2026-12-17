package goreach

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/not_selected"
	lintConstant "github.com/funtimecoding/soil/pkg/lint/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/system"
)

func TranscriptPath(
	x context.Context,
	flag string,
	positionals []string,
	identifier string,
	home string,
) (string, error) {
	if flag != "" {
		return flag, nil
	}

	if len(positionals) > 0 {
		resolved, e := resolveSession(x, positionals[0])

		if e != nil {
			return "", e
		}

		identifier = resolved
	}

	if identifier == "" {
		return "", not_selected.Format(
			"no session: name one, or run inside a session",
		)
	}

	matches := system.Glob(
		system.HomePath(
			home,
			lintConstant.ProjectsDirectory,
			"*",
			join.Empty(identifier, lintConstant.TranscriptSuffix),
		),
	)

	if len(matches) == 0 {
		return "", not_found.Format("no transcript for session %s", identifier)
	}

	return matches[0], nil
}
