package main

import (
	"fmt"
	"log"
	"github.com/theshantanujoshi/anchor"
)

func main() {
	pattern, err := regex.Compile(`(?<word>ab){2}`, regex.CompileOptions{})
	if err != nil {
		log.Fatal(err)
	}
	input := "xxababyy"
	match, err := pattern.Search(input)
	if err != nil {
		log.Fatal(err)
	}
	if match == nil {
		log.Fatal("expected a match")
	}
	word, exists := pattern.NamedCapture(match, "word")
	if !exists || word.Start < 0 {
		log.Fatal("word did not participate")
	}
	fmt.Printf("match=%s word=%s backend=%s\n", input[match.Start:match.End], input[word.Start:word.End], pattern.Backend())
}
