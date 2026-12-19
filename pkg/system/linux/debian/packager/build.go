package packager

import (
	"context"
	"github.com/funtimecoding/soil/pkg/system/linux/debian"
)

func (p *Packager) Build(x context.Context) {
	debian.BuildPackage(x, p.Root)
}
