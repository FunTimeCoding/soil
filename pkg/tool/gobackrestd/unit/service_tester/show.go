package service_tester

import (
	"context"
	"github.com/funtimecoding/soil/pkg/system/linux/systemd/show"
	"time"
)

func (o *Tester) Show(
	_ context.Context,
	name string,
) (*show.Result, error) {
	if r, okay := o.units[name]; okay {
		return r, nil
	}

	return show.New("not-found", "inactive", "success", time.Time{}), nil
}
