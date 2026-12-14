package scan

import (
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/scan/audit_configuration"
	"github.com/funtimecoding/soil/pkg/vfs"
	"io/fs"
	"path/filepath"
)

func scanService(
	v fs.FS,
	path string,
	name string,
	repo string,
	c *audit_configuration.Configuration,
) *Service {
	s := &Service{Name: name, Repo: repo, Path: path}
	s.ModelContext = vfs.DirectoryExists(
		v,
		filepath.Join(path, constant.ModelContextDirectory),
	)
	s.Server = vfs.DirectoryExists(
		v,
		filepath.Join(path, constant.ServerDirectory),
	)
	s.Web = vfs.DirectoryExists(v, filepath.Join(path, constant.WebDirectory))
	s.Store = vfs.DirectoryExists(v, filepath.Join(path, "store"))
	s.Generated = vfs.DirectoryExists(
		v,
		filepath.Join(path, constant.GeneratedDirectory),
	)
	s.Convert = vfs.DirectoryExists(v, filepath.Join(path, "convert"))
	s.Client = vfs.DirectoryExists(v, filepath.Join(path, "client"))
	s.Types = vfs.DirectoryExists(v, filepath.Join(path, "types"))
	s.Model = vfs.DirectoryExists(v, filepath.Join(path, "model"))
	s.ConstantDirectory = vfs.DirectoryExists(
		v,
		filepath.Join(path, constant.ConstantDirectory),
	)
	s.ConstantFile = !s.ConstantDirectory && vfs.Exists(
		v,
		filepath.Join(path, constant.ConstantFileName),
	)
	s.Worker = vfs.DirectoryExists(
		v,
		filepath.Join(path, constant.WorkerDirectory),
	)
	s.IntegrationTests = vfs.DirectoryExists(
		v,
		filepath.Join(path, systemConstant.IntegrationPath),
	)
	s.Option = vfs.DirectoryExists(v, filepath.Join(path, "option"))
	s.Run = vfs.Exists(v, filepath.Join(path, "run.go"))

	if !s.hasCapability() {
		return nil
	}

	s.collectWarnings(v, path, c)

	return s
}
