package saved

func New(
	path string,
	title string,
	size int,
	mediaType string,
) *Saved {
	return &Saved{
		Path:      path,
		Title:     title,
		Size:      size,
		MediaType: mediaType,
	}
}
