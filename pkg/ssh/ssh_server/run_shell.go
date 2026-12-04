package ssh_server

import "golang.org/x/crypto/ssh"

func (s *Server) runShell(c ssh.Channel) {
	defer s.group.Done()
	s.mutex.Lock()
	f := s.shell
	s.mutex.Unlock()
	f(c)
}
