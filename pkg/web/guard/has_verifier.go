package guard

func (g *Mux) HasVerifier() bool {
	return g.verifier != nil
}
