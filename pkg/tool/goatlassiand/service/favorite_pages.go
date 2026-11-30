package service

import "github.com/funtimecoding/soil/pkg/atlassian/confluence/page"

func (s *Service) FavoritePages() []*page.Page {
	return s.CurrentPlate().Favorites
}
