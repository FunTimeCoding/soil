package service

import (
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gocredentiald/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocredentiald/service/credential"
	"github.com/tobischo/gokeepasslib/v3"
	"strings"
)

func (s *Service) HostEntries(host string) ([]*credential.Credential, error) {
	if host == "" || strings.ContainsAny(host, constant.HostForbidden) {
		return nil, validation.New("host is not a bare host name: %q", host)
	}

	needle := strings.ToLower(host)
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.refresh()
	result := []*credential.Credential{}
	s.client.Walk(
		func(
			path string,
			_ *gokeepasslib.Group,
			entry *gokeepasslib.Entry,
		) {
			if locatorHost(entry.GetContent(constant.LocatorKey)) == needle {
				result = append(result, describe(path, entry))
			}
		},
	)

	return result, nil
}
