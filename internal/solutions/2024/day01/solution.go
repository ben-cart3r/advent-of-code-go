package day01

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/ben-cart3r/advent-of-code-go/internal/registry"
)

func init() {
  registry.Register(2024, 1, registry.Solution{
    Part1: Part1,
    Part2: Part2,
  })
}

func Part1(input string) (string, error) {
  l, r := parse(input)
  sum := 0

  slices.Sort(l)
  slices.Sort(r)

  for idx, v := range l {
    sum += diff(v, r[idx])
  }
  
  return fmt.Sprintf("%v", sum), nil
}

func Part2(input string) (string, error) {
  l, r := parse(input)
  similarity := 0

  counts := make(map[int]int)
  for _, v := range r {
    counts[v]++
  }

  for _, v := range l {
    similarity += v * counts[v]
  }

  return fmt.Sprintf("%v", similarity), nil
}

func parse(input string) ([]int, []int) {
  var l []int
  var r []int

  for _, row := range strings.Split(input, "\n") {
    for idx, col := range strings.Fields(row) {
      i, err := strconv.Atoi(col)
      if err != nil {
        panic(err)
      }
      if idx == 0 {
        l = append(l, i)
      } else {
        r = append(r, i)
      }
    }
  }

  return l, r
}

func diff(a int, b int) int {
  if a > b {
    return a - b
  }

  return b - a
}
