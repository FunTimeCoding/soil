package service_tester

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/constant"
	"path/filepath"
)

func (o *Tester) Path(name string) string {
	return filepath.Join(
		o.Directory,
		join.Empty(name, constant.FixtureStoreExtension),
	)
}
