package openbao

import "github.com/openbao/openbao/api/v2"

func field(
	s *api.Secret,
	name string,
) string {
	result, _ := s.Data[name].(string)

	return result
}
