package shelf

type Entry struct {
	SentTo string `json:"to"`
}

type Finder interface {
	EntryByName(name string) *Entry
}

func (e *Entry) CopyFor(name string) *Entry {
	return e
}

func ListOf(v []string) []string {
	itemsOf := v

	return itemsOf
}
