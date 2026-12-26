package scan

import (
	"github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/scan/audit_configuration"
	"github.com/funtimecoding/soil/pkg/vfs"
	"io/fs"
	"path/filepath"
)

func (s *Service) collectWarnings(
	v fs.FS,
	path string,
	configuration *audit_configuration.Configuration,
) {
	s.checkStaleDirectories(v, path)
	s.checkModelContext(v, path)
	s.checkGuardBattery(v, path)
	s.checkServiceMount(v, path)
	s.checkRecordingMiddleware(v, path)
	s.checkRootRoutes(v, path)
	s.checkTopLevelArgument(v, path)
	s.checkTopLevelResponse(v, path)
	s.checkOption(path)
	s.checkRun(path)
	s.checkSuffix(path)
	s.checkIdentity(v, path)
	s.checkWebArgument(v, path)
	s.checkOpenAPI(v, path)
	s.checkVersionedPaths(v, path)
	s.checkClientOptions(v, path)
	s.checkSharedError(v, path)
	s.checkStrictServer(v, path)
	s.checkErrorHandling(v, path, configuration)
	s.checkServerPatterns(v, path)
	s.checkSurfaceHoldsDaemon(v, path)

	if vfs.DirectoryExists(v, filepath.Join(path, constant.DaemonDirectory)) {
		s.checkDaemonShape(v, path)
		s.checkPackageRoles(v, path, configuration)
	} else {
		s.checkMissingDaemon(v, path)
	}
}
