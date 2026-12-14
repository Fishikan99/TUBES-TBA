package main

import "strings"

func Splitter(source string) []string {
	var lexemes []string
	var current strings.Builder

	flush := func() {
		if current.Len() > 0 {
			lexemes = append(lexemes, current.String())
			current.Reset()
		}
	}

	for _, r := range source {
		if r == ' ' || r == '\t' || r == '\n' || r == '\r' {
			flush()
			continue
		}

		switch r {
		case '=', '+', '-', '*', '/', '(', ')', ';':
			flush()
			lexemes = append(lexemes, string(r))
		default:
			current.WriteRune(r)
		}
	}

	flush()
	return lexemes
}