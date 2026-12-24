package spacing

func (s *Spacing) step(
	line string,
	number int,
) {
	if s.passRawString(line) {
		return
	}

	h := s.shape(line, number)
	s.trackBlocks(h)
	s.trackParentheses(line)

	if !h.Blank && s.pendingBlank && s.decideHeldBlank(h) {
		return
	}

	s.requireBlanks(h)

	if h.Blank && s.previousBlank {
		s.extraneousBlank(h)

		return
	}

	if h.Blank {
		s.holdBlank(number)

		return
	}

	s.report.ChangedLine(line)
	s.closeBlock(h)
	s.previousLine = line
	s.previousBlank = h.Blank
}
