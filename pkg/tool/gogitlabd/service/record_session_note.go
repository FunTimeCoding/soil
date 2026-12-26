package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/model/session_note"
	"time"
)

func (s *Service) recordSessionNote(
	x context.Context,
	instance string,
	identifier int64,
	callsign string,
) error {
	if s.store == nil || callsign == "" {
		return nil
	}

	return s.store.SaveSessionNote(
		context.WithoutCancel(x),
		session_note.New(instance, identifier, callsign, time.Now()),
	)
}
