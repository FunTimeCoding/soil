package service

import (
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/store/entry"
	"strings"
)

func check(e *entry.Entry) error {
	if e.Action == "" {
		return validation.New("action is required")
	}

	if strings.TrimSpace(e.Actor.Identifier) == "" {
		return validation.New(constant.ActorRequired)
	}

	return nil
}
