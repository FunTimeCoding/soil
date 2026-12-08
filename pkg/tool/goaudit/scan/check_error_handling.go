package scan

import (
	"github.com/funtimecoding/soil/pkg/tool/goaudit/scan/audit_configuration"
	"io/fs"
)

func (s *Service) checkErrorHandling(
	v fs.FS,
	path string,
	configuration *audit_configuration.Configuration,
) {
	if !s.Generated || !s.Server {
		return
	}

	var suppress map[string][]string

	if configuration.Suppress != nil {
		suppress = configuration.Suppress[s.Name]
	}

	s.Concerns = append(
		s.Concerns,
		errorHandlingConcerns(v, path, s.Name, suppress)...,
	)
}
