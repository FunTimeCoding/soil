package search_index

import "context"

func (i *Index) Append(
	x context.Context,
	session string,
	path string,
) error {
	i.mutex.Lock()
	defer i.mutex.Unlock()

	return i.appendFile(x, session, path)
}
