package squad_fight

func (f *Fight) SharedPeople(o *Fight) float64 {
	smaller := min(len(f.People), len(o.People))

	if smaller == 0 {
		return 0
	}

	shared := 0

	for account := range f.People {
		if o.People[account] {
			shared++
		}
	}

	return float64(shared) / float64(smaller)
}
