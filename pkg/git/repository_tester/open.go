package repository_tester

func Open(clone string) *Tester {
	return &Tester{Clone: clone}
}
