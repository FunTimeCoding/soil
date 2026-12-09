package service

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"time"
)

func (s *Service) SendKeys(
	x context.Context,
	identifier string,
	keys []string,
	interval time.Duration,
) error {
	if len(keys) == 0 {
		return validation.New("keys is required")
	}

	interval = max(interval, s.keyInterval)

	return s.guard.Attempt(
		context.WithoutCancel(x),
		func(y context.Context) error {
			for i, key := range keys {
				if i > 0 {
					time.Sleep(interval)
				}

				if e := s.client.SendKey(y, identifier, key); e != nil {
					return fmt.Errorf("step %d: %w", i+1, e)
				}
			}

			return nil
		},
	)
}
