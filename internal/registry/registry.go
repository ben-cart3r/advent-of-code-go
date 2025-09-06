package registry

type Solution struct {
	Part1 func(string) (string, error)
	Part2 func(string) (string, error)
}

var solutions = map[int]map[int]Solution{}

func Register(year int, day int, solution Solution) {
	if solutions[year] == nil {
		solutions[year] = make(map[int]Solution)
	}
	solutions[year][day] = solution
}

func Get(year int, day int) (Solution, bool) {
	solution, ok := solutions[year][day]
	return solution, ok
}