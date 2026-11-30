package service

import "github.com/funtimecoding/soil/pkg/atlassian/confluence/page"

func (s *Service) WatchedPages() []*page.Page {
	return s.CurrentPlate().Watched
}
