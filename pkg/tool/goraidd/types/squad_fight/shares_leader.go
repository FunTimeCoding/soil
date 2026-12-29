package squad_fight

func (f *Fight) SharesLeader(o *Fight) bool {
	for account := range f.Leaders {
		if _, okay := o.Leaders[account]; okay {
			return true
		}
	}

	return false
}
