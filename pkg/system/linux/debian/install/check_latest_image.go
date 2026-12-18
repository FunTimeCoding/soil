package install

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/strings"
	"github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/system/linux/debian/install/image"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
)

func CheckLatestImage(x context.Context) {
	base := locator.New(constant.DebianImage)
	r := requester.New(base)
	defer r.Close()
	listing, e := r.Bytes(
		x,
		request.Absolute(
			base.Copy().Path("/cdimage/release/current/arm64/iso-cd").
				Trail().
				String(),
		),
	)
	errors.PanicOnError(e)

	for _, i := range strings.DeleteDuplicates(image.FindNames(string(listing))) {
		fmt.Printf("Image: %s\n", i)
	}
}
