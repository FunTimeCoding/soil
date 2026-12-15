package service

import "github.com/funtimecoding/soil/pkg/time/window"

func (s *Service) RecentWindow(w *window.Window) *window.Window {
	return s.reader.RecentWindow(w)
}
