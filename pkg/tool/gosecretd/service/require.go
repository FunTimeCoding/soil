package service

import (
	"github.com/funtimecoding/soil/pkg/errors/not_configured"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/constant"
)

func (s *Service) require(
	value string,
	reason string,
) error {
	if s.mount == "" {
		return not_configured.Format(constant.AuthorityMissing)
	}

	if value == "" {
		return validation.New("%s", reason)
	}

	return nil
}
