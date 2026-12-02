package held_store

import "github.com/funtimecoding/soil/pkg/tool/gosqlited/types/holder"

func (s *Store) Hold(
	process int,
	command string,
) {
	s.Holders = append(s.Holders, holder.New(process, command))
}
