package host_index

import "strings"

func (s *Index) Assign(
	address string,
	holder string,
) {
	p, okay := s.name[strings.ToLower(holder)]

	if !okay {
		return
	}

	key := bareAddress(address)

	if _, taken := s.address[key]; !taken {
		s.address[key] = p
	}
}
