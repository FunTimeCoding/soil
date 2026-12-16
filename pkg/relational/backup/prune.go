package backup

import "time"

func (s *Store) Prune(
	instance string,
	now time.Time,
) ([]string, error) {
	if s.keep <= 0 {
		return nil, nil
	}

	listed, e := s.List(instance)

	if e != nil {
		return nil, e
	}

	var result []string

	for i, b := range listed {
		if i == 0 || now.Sub(b.Time) < s.keep {
			continue
		}

		if f := s.Remove(instance, b.Name); f != nil {
			return result, f
		}

		result = append(result, b.Name)
	}

	return result, nil
}
