package main

import (
	"flag"
	"github.com/ben-cart3r/advent-of-code-go/internal/runner"
	"log"

	_ "github.com/ben-cart3r/advent-of-code-go/internal/solutions"
)

func main() {
	year := flag.Int("year", 0, "Year of the Advent of Code")
	day := flag.Int("day", 0, "Day of the Advent of Code")
	inputFile := flag.String("input", "", "Input file path")

	flag.Parse()

	if err := runner.Run(*year, *day, *inputFile); err != nil {
		log.Fatalf("Error: %v\n", err)
	}
}
