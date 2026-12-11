package unclosed_resource

func (s *Summaries) settleInert(conditional map[string][]string) {
	for changed := true; changed; {
		changed = false

		for k, held := range conditional {
			if s.inert[k] || !s.allInert(held) {
				continue
			}

			s.inert[k] = true
			changed = true
		}
	}
}
