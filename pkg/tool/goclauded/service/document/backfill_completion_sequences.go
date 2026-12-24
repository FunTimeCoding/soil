package document

import "context"

func (s *Service) backfillCompletionSequences(x context.Context) error {
	completions, e := s.store.ListCompletions(x)

	if e != nil {
		return e
	}

	sessions := map[string]int{}

	for _, c := range completions {
		if c.Sequence > 0 {
			if c.Sequence > sessions[c.SessionIdentifier] {
				sessions[c.SessionIdentifier] = c.Sequence
			}

			continue
		}

		sessions[c.SessionIdentifier]++

		if f := s.store.UpdateCompletionSequence(
			x,
			c.Identifier,
			sessions[c.SessionIdentifier],
		); f != nil {
			return f
		}
	}

	return nil
}
