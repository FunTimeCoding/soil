package relational

func (d *Database) Close() {
	d.client.Close()
	CloseMapper(d.mapper)
}
