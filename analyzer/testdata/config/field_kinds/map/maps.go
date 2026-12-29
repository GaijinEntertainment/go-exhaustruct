package maps

type Stats struct {
	Processed int
	States    map[string]int
	Counts    map[string]int
}

func shouldFailMissingMapBeforeIncrement() {
	s := Stats{States: make(map[string]int)} // want "maps.Stats is missing field Counts$"
	s.Counts["key"]++
}

func shouldFailMissingMapBeforeAddAssign() {
	s := Stats{States: make(map[string]int)} // want "maps.Stats is missing field Counts$"
	s.Counts["key"] += 2
}

func shouldFailMissingMapBeforeAssignment() {
	s := Stats{States: make(map[string]int)} // want "maps.Stats is missing field Counts$"
	s.Counts["key"] = 1
}

func shouldPassWithBothMapsInitialized() {
	s := Stats{States: make(map[string]int), Counts: make(map[string]int)}
	s.Counts["key"]++
}
