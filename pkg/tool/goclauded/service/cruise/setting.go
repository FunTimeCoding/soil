package cruise

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/cruise_setting"
)

func (s *Service) Setting(
	x context.Context,
	sessionIdentifier string,
) (*cruise_setting.Setting, error) {
	return s.store.CruiseSetting(x, sessionIdentifier)
}
