package service

import (
	"context"
	browserConstant "github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/browser/firefox/download"
	"github.com/funtimecoding/soil/pkg/errors/validation"
)

func (s *Service) DownloadFile(
	x context.Context,
	l string,
	path string,
) (*download.Download, error) {
	if l == "" {
		return nil, validation.New(browserConstant.FirefoxLocatorRequired)
	}

	return s.client.DownloadFile(x, l, path)
}
