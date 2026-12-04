package ssh_server

import "golang.org/x/crypto/ssh"

func (s *Server) WithShell(f func(ssh.Channel)) *Server {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.shell = f

	return s
}
