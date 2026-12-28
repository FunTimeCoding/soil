package service

import (
	gw2Constant "github.com/funtimecoding/soil/pkg/gw2/constant"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/types/log_file"
	"os"
	"strings"
)

func (s *Service) LogFiles() ([]*log_file.File, error) {
	entries, e := os.ReadDir(s.logPath)

	if e != nil {
		return nil, e
	}

	var result []*log_file.File

	for _, n := range entries {
		if n.IsDir() || !strings.HasSuffix(
			n.Name(),
			gw2Constant.ZippedLogSuffix,
		) {
			continue
		}

		i, f := n.Info()

		if f != nil {
			return nil, f
		}

		result = append(result, log_file.New(n.Name(), i.Size()))
	}

	return result, nil
}
