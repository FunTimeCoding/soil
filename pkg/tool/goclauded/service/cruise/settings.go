package cruise

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/cruise_setting"
)

func (s *Service) Settings(
	x context.Context,
	sessionIdentifiers []string,
) (map[string]*cruise_setting.Setting, error) {
	return s.store.CruiseSettings(x, sessionIdentifiers)
}
