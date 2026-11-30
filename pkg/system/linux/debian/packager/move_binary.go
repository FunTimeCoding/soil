package packager

import (
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/join"
)

func (p *Packager) MoveBinary() {
	system.MakeDirectory(p.BinaryRoot)
	system.Move(
		system.ResolvePath(p.Directory, p.ExecutablePath),
		join.Absolute(p.BinaryRoot, p.ExecutableName),
	)
}
