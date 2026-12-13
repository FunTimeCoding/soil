package metric

func (s *Service) GraphLink(
	instance string,
	expression string,
) (string, error) {
	p, e := s.pool.Client(instance)

	if e != nil {
		return "", e
	}

	return p.Client().GraphLink(expression), nil
}
