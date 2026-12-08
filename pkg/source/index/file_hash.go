package index

func (s *Snapshot) fileHash(files []string) string {
	return hashFiles(files, s.sumOf)
}
