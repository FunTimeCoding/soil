package state

import "github.com/funtimecoding/soil/pkg/browser/chromium/tab"

func New(
	t *tab.Tab,
	ready string,
) *State {
	return &State{
		Identifier: t.Identifier,
		Title:      t.Title,
		Locator:    t.Locator,
		Type:       t.Type,
		Ready:      ready,
	}
}
