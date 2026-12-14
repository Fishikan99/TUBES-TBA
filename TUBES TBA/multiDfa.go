package main

import "fmt"

type Token struct {
	Lexeme string
	Type   string
}

type dfaRule struct {
	name string
	run  func(string) (string, bool)
}

func MultiDFA(lexemes []string, trace bool) ([]Token, string, bool) {
	rules := []dfaRule{
		{"dfaVariable", dfaVariable},
		{"dfaInteger", dfaInteger},
		{"dfaAssignOp", dfaAssignOp},
		{"dfaArithOp", dfaArithOp},
		{"dfaDelimiter", dfaDelimiter},
	}

	var tokens []Token

	if trace {
		fmt.Println("\n[PROSES MULTI-DFA]")
	}

	for i, word := range lexemes {
		matchedType := ""
		matchedDFA := ""

		for _, rule := range rules {
			if tok, ok := rule.run(word); ok {
				matchedType = tok
				matchedDFA = rule.name
				break
			}
		}

		if matchedType == "" {
			if trace {
				fmt.Printf("  #%d %-12q -> DITOLAK (tidak cocok dengan 5 DFA)\n", i+1, word)
			}
			return nil, word, false
		}

		if trace {
			fmt.Printf("  #%d %-12q -> %-13s -> %s\n", i+1, word, matchedDFA, matchedType)
		}

		tokens = append(tokens, Token{
			Lexeme: word,
			Type:   matchedType,
		})
	}

	return tokens, "", true
}

// 1. dfaVariable: q0 -> q1 (VAR)
func dfaVariable(word string) (string, bool) {
	transition := map[string]map[string]string{
		"q0": {"letter": "q1", "_": "q1"},
		"q1": {"letter": "q1", "digit": "q1", "_": "q1"},
	}

	state := "q0"
	for _, ch := range word {
		var input string
		switch {
		case isLetter(ch):
			input = "letter"
		case isDigit(ch):
			input = "digit"
		case ch == '_':
			input = "_"
		default:
			return "", false
		}

		next, ok := transition[state][input]
		if !ok {
			return "", false
		}
		state = next
	}

	return "VAR", state == "q1"
}

// 2. dfaInteger: q0 -> q1 (INT_LIT)
func dfaInteger(word string) (string, bool) {
	transition := map[string]map[string]string{
		"q0": {"digit": "q1"},
		"q1": {"digit": "q1"},
	}

	state := "q0"
	for _, ch := range word {
		if !isDigit(ch) {
			return "", false
		}
		next, ok := transition[state]["digit"]
		if !ok {
			return "", false
		}
		state = next
	}

	return "INT_LIT", state == "q1"
}

// 3. dfaAssignOp: q0 -> q1 (ASSIGN)
func dfaAssignOp(word string) (string, bool) {
	transition := map[string]map[rune]string{
		"q0": {'=': "q1"},
	}

	state := "q0"
	for _, ch := range word {
		next, ok := transition[state][ch]
		if !ok {
			return "", false
		}
		state = next
	}

	return "ASSIGN", state == "q1"
}

// 4. dfaArithOp: q0 -> q1 (ARITH_OP)
func dfaArithOp(word string) (string, bool) {
	transition := map[string]map[rune]string{
		"q0": {'+': "q1", '-': "q1", '*': "q1", '/': "q1"},
	}

	state := "q0"
	for _, ch := range word {
		next, ok := transition[state][ch]
		if !ok {
			return "", false
		}
		state = next
	}

	return "ARITH_OP", state == "q1"
}

// 5. dfaDelimiter: q0 -> q1 (LPAREN), q2 (RPAREN), q3 (SEMI)
func dfaDelimiter(word string) (string, bool) {
	transition := map[string]map[rune]string{
		"q0": {'(': "q1", ')': "q2", ';': "q3"},
	}

	state := "q0"
	for _, ch := range word {
		next, ok := transition[state][ch]
		if !ok {
			return "", false
		}
		state = next
	}

	switch state {
	case "q1":
		return "LPAREN", true
	case "q2":
		return "RPAREN", true
	case "q3":
		return "SEMI", true
	default:
		return "", false
	}
}

func isLetter(ch rune) bool {
	return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z')
}

func isDigit(ch rune) bool {
	return ch >= '0' && ch <= '9'
}