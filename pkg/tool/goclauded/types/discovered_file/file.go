package discovered_file

import "time"

type File struct {
	Name        string
	Path        string
	ContentHash string
	Content     string
	ModifyTime  time.Time
}
