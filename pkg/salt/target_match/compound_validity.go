package target_match

import "github.com/funtimecoding/soil/pkg/salt/constant"

func compoundValidity(tokens []string) bool {
	depth := 0
	operand := false
	negated := false

	for _, token := range tokens {
		switch token {
		case constant.CompoundAnd, constant.CompoundOr:
			if !operand {
				return false
			}

			operand = false
		case constant.CompoundNot:
			if negated {
				return false
			}

			operand = false
		case constant.CompoundOpen:
			if operand {
				return false
			}

			depth++
		case constant.CompoundClose:
			if !operand || depth == 0 {
				return false
			}

			depth--
		default:
			if operand {
				return false
			}

			operand = true
		}

		negated = token == constant.CompoundNot
	}

	return operand && depth == 0
}
