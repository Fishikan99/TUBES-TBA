package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	trace := flag.Bool("trace", false, "Tampilkan detail proses Splitter dan Multi-DFA")
	flag.Parse()

	if flag.NArg() < 1 {
		fmt.Println("Cara penggunaan: go run . [-trace] <nama_file.cpp>")
		os.Exit(1)
	}

	fileName := flag.Arg(0)

	source, err := os.ReadFile(fileName)
	if err != nil {
		fmt.Printf("Gagal membaca file: %v\n", err)
		os.Exit(1)
	}

	lexemes := Splitter(string(source))
	if *trace {
		fmt.Println("[PROSES SPLITTER]")
		fmt.Printf("  Total potongan : %d\n", len(lexemes))
		fmt.Printf("  Daftar lexeme  : %q\n", lexemes)
	}

	tokens, _, valid := MultiDFA(lexemes, *trace)
	if !valid {
		if *trace {
			fmt.Println("\n[STATUS AKHIR]")
		}
		fmt.Println("Syntax Error")
		return
	}

	fmt.Println("\nHASIL ANALISIS LEXICAL")
	fmt.Println("----------------------")
	for i, token := range tokens {
		fmt.Printf("%d. %-15s -> %s\n", i+1, token.Lexeme, token.Type)
	}

	fmt.Println("----------------------")
	fmt.Println("Jumlah lexeme:", len(lexemes))
	fmt.Println("Status: Lexical Analysis Berhasil")
}