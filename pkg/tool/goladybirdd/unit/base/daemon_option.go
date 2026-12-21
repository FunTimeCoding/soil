package base

import (
	"github.com/funtimecoding/soil/pkg/browser/face"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/ladybird_option"
	credentialFace "github.com/funtimecoding/soil/pkg/tool/gocredentiald/face"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/option"
	"path/filepath"
)

func (s *Server) daemonOption() *option.Ladybird {
	result := option.New()
	result.DownloadDirectory = s.t.TempDir()
	result.LitePath = filepath.Join(s.t.TempDir(), "goladybirdd.sqlite")
	result.ProfilePath = s.profile
	result.Client = func(p *ladybird_option.Option) face.LadybirdClient {
		s.Client.Configure(p)

		return s.Client
	}

	if s.credential {
		result.Credential = func() credentialFace.Client { return s.Credential }
	}

	return result
}
