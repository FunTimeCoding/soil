package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/brave"
	"github.com/funtimecoding/soil/pkg/brave/constant"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/errors"
)

func Profile(x context.Context) {
	s := settings()
	profiles, e := brave.Profiles(s)
	errors.PanicOnError(e)

	for _, p := range profiles {
		console.Format("Profile: %+v\n", p)

		if false {
			if p.Profile == constant.Profile2 {
				brave.OpenProfile(x, s, p.Profile)
			}
		}
	}
}
