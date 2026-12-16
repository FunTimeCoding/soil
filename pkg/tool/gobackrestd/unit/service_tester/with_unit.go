package service_tester

import (
	"github.com/funtimecoding/soil/pkg/system/linux/systemd/show"
	"time"
)

func (o *Tester) WithUnit(
	name string,
	active string,
	result string,
	end time.Time,
) *Tester {
	o.Unit = append(o.Unit, name)
	o.units[name] = show.New("loaded", active, result, end)

	return o
}
