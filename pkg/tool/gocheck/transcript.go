package gocheck

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gocheck/constant"
	"github.com/funtimecoding/soil/pkg/tool/goreach"
)

func Transcript(
	x context.Context,
	reach string,
	identifier string,
	home string,
) (string, error) {
	var session []string

	if reach != constant.OwnSession {
		session = []string{reach}
	}

	return goreach.TranscriptPath(x, "", session, identifier, home)
}
