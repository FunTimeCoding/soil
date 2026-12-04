package state_reader

import "github.com/funtimecoding/soil/pkg/salt/constant"

func (r *Reader) owner() string {
	if r.section != constant.ReaderSectionState {
		return ""
	}

	return r.state
}
