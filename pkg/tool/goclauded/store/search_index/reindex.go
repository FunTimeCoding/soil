package search_index

import "context"

func (i *Index) Reindex(
	x context.Context,
	session string,
	path string,
) error {
	i.mutex.Lock()
	defer i.mutex.Unlock()

	if _, e := i.remove(x, session); e != nil {
		return e
	}

	return i.appendFile(x, session, path)
}
