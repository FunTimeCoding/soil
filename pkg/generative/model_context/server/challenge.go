package server

import (
	"fmt"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"net/url"
)

func (s *Server) challenge() string {
	metadata := url.URL{
		Scheme: s.resource.Scheme,
		Host:   s.resource.Host,
		Path:   s.metadataPath(),
	}

	return fmt.Sprintf(webConstant.ResourceChallengeFormat, metadata.String())
}
