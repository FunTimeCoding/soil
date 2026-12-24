package classify_prompt

type Prompt struct {
	instructions string
	subject      string
	answerFormat string
	choices      []string
	examples     []string
}
