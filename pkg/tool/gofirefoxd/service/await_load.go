package service

import "github.com/funtimecoding/soil/pkg/browser/firefox/tab"

func (s *Service) AwaitLoad(
	identifier int,
	selector string,
	timeout int,
) (*tab.Tab, error) {
	return s.client.AwaitLoad(identifier, selector, timeout)
}
