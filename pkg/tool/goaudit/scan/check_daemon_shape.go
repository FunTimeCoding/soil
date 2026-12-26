package scan

import (
	"fmt"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	"github.com/funtimecoding/soil/pkg/vfs"
	"io/fs"
	"path/filepath"
	"strings"
)

func (s *Service) checkDaemonShape(
	v fs.FS,
	path string,
) {
	s.checkServiceLayout(v, path)
	s.checkDaemonRecorder(v, path)
	f := parseWebFile(v, filepath.Join(path, "run.go"))

	if f == nil {
		return
	}

	for _, name := range runConstructors(f) {
		if owner, _, _ := strings.Cut(
			name,
			stringsConstant.Dot,
		); owner == constant.ClockPackage {
			s.addConcern(
				constant.RunBuildsClockKey,
				fmt.Sprintf(constant.RunBuildsClockText, name),
				path,
			)

			continue
		}

		s.addConcern(
			constant.RunBuildsClientKey,
			formatRunBuildsClient(name),
			path,
		)
	}

	if callsFunction(f, constant.MetricPackage, constant.NewFunction) &&
		callsFunction(f, "", constant.WorkersMethod) &&
		!callsFunction(f, "", constant.PeersMethod) {
		s.addConcern(
			constant.UnmeasuredPeersKey,
			constant.UnmeasuredPeersText,
			path,
		)
	}

	if vfs.Exists(
		v,
		filepath.Join(path, constant.DaemonDirectory, constant.DaemonCloseFile),
	) && callsPackage(f, constant.DaemonPackage) && !defersClose(f) {
		s.addConcern(
			constant.DaemonNotClosedKey,
			constant.DaemonNotClosedText,
			path,
		)
	}
}
