package unclosed_resource

func (s *Summaries) allInert(keys []string) bool {
	for _, k := range keys {
		if !s.inert[k] {
			return false
		}
	}

	return true
}
