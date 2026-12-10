package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/teams/destination"
	"github.com/funtimecoding/soil/pkg/chat/teams/message"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"regexp"
	"strings"
)

func (s *Service) post(
	x context.Context,
	d *destination.Destination,
	text string,
	mention []string,
) (*message.Message, error) {
	if strings.TrimSpace(text) == "" {
		return nil, validation.New("message is empty")
	}

	mentioned, e := s.resolveMembers(x, d, mention)

	if e != nil {
		return nil, e
	}

	for i, m := range mentioned {
		text = regexp.MustCompile(
			join.Empty("(?i)@", regexp.QuoteMeta(mention[i])),
		).ReplaceAllLiteralString(text, join.Empty("@", m.Name))
	}

	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) (*message.Message, error) {
			return s.client.Post(y, d, text, mentioned)
		},
	)
}
