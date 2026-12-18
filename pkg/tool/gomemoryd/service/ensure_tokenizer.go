package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/anthropic/tokenizer"
)

func (s *Service) ensureTokenizer(x context.Context) error {
	if s.tokenizer != nil {
		return nil
	}

	e, f := tokenizer.New(x, s.home)

	if f != nil {
		return f
	}

	s.tokenizer = e

	return nil
}
