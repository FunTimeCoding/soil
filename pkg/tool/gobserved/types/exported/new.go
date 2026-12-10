package exported

func New(
	file string,
	dropped []string,
) *Exported {
	return &Exported{File: file, Dropped: dropped}
}
