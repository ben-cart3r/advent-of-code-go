package day01

import (
	"fmt"

	"github.com/ben-cart3r/advent-of-code-go/internal/registry"
)

func init() {
	registry.Register(2024, 1, registry.Solution{
		Part1: Part1,
		Part2: Part2,
	})
}

func Part1(input string) (string, error) {
	return fmt.Sprintf("Part 1: %s", input), nil
}

func Part2(input string) (string, error) {
	return fmt.Sprintf("Part 2: %s", input), nil
}
