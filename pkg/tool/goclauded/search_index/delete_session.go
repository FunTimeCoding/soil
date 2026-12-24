package search_index

import "context"

func (i *Index) DeleteSession(x context.Context, session string) (int, error) {
	i.mutex.Lock()
	defer i.mutex.Unlock()

	return i.remove(x, session)
}
