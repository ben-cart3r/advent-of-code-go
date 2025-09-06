package runner

import (
	"fmt"
	"github.com/ben-cart3r/advent-of-code-go/internal/input"
	"github.com/ben-cart3r/advent-of-code-go/internal/registry"
)

func Run(year int, day int, inputFile string) error {
	solution, ok := registry.Get(year, day)
	if !ok {
		return fmt.Errorf("no solution registered for year %d, day %d", year, day)
	}

	data, err := input.Load(year, day, inputFile)
	if err != nil {
		return fmt.Errorf("error loading input data: %w", err)
	}

	part1Result, err := solution.Part1(data)
	if err != nil {
		return fmt.Errorf("error solving part 1: %w", err)
	} else {
		fmt.Printf("Part 1 result: %s\n", part1Result)
	}

	part2Result, err := solution.Part2(data)
	if err != nil {
		return fmt.Errorf("error solving part 2: %w", err)
	} else {
		fmt.Printf("Part 2 result: %s\n", part2Result)
	}

	return nil
}
