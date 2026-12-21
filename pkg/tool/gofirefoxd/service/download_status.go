package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/firefox/download"
)

func (s *Service) DownloadStatus(x context.Context, identifier int) ([]*download.Download, error) {
	return s.client.DownloadStatus(x, identifier)
}
