package file_download

func (d *Download) WithHeader(
	key string,
	value string,
) *Download {
	d.header.Add(key, value)

	return d
}
