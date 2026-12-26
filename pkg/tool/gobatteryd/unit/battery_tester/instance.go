package battery_tester

import (
	"github.com/funtimecoding/soil/pkg/nut/fixture"
	"github.com/funtimecoding/soil/pkg/tool/gobatteryd/types/nut_instance"
)

func Instance(
	name string,
	s *fixture.Server,
) *nut_instance.Instance {
	return nut_instance.New(name, s.Host(), s.Port())
}
