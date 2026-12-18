package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/system/linux/debian/aptly"
)

func Upload(x context.Context) {
	c := aptly.New("apt.example.org", 443, false, "admin", "passwd")
	defer c.Close()
	errors.PanicOnError(c.Upload(x, "gohw-0.0.142", "gohw_0.0.142-1_amd64.deb"))
	errors.PanicOnError(c.AddToRepository(x, "rolling", "gohw-0.0.142", false))

	if false {
		errors.PanicOnError(
			c.PublishRepository(
				x,
				"rolling",
				"rolling",
				[]string{"amd64"},
				"/etc/aptly/passphrase",
			),
		)
	}

	errors.PanicOnError(c.UpdatePublish(x, "rolling", "/etc/aptly/passphrase"))
}
