package service

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/constant"
)

func (s *Service) applicationLink(name string) string {
	if s.argocdLocator == "" {
		return ""
	}

	return fmt.Sprintf(
		constant.ApplicationLinkFormat,
		s.argocdLocator,
		constant.Argocd,
		name,
	)
}
