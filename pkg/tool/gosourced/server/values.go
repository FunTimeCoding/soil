package server

func values(p *[]string) []string {
	if p == nil {
		return nil
	}

	return *p
}
