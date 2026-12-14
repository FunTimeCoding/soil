package base

import (
	"github.com/funtimecoding/soil/pkg/browser/face"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/option"
)

func (s *Server) daemonOption() *option.Chrome {
	result := option.New()
	result.DownloadDirectory = s.t.TempDir()
	result.Chromium = func() face.ChromiumClient { return s.Chromium }

	return result
}
