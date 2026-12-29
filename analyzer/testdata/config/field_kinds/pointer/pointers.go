package pointers

type Counter struct {
	Value  *int
	Labels map[string]string
}

func shouldFailMissingPointerBeforeDereference() int {
	c := Counter{} // want "pointers.Counter is missing field Value$"
	return *c.Value
}

func shouldPassWithPointerInitialized() int {
	c := Counter{Value: new(int)}
	return *c.Value
}
