package entry

func New(
	key string,
	value string,
) *Entry {
	return &Entry{Key: key, Value: value}
}
