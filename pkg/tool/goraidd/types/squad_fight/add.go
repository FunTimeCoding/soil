package squad_fight

func (f *Fight) Add(
	account string,
	character string,
	leads bool,
) {
	f.People[account] = true

	if leads {
		f.Leaders[account] = character
	}
}
