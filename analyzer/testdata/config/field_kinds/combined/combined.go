package combined

type Box[T any] struct {
	Value T
}

func checkInstantiatedFields() {
	_ = Box[int]{}
	_ = Box[map[string]int]{} // want "combined.Box is missing field Value$"
	_ = Box[*int]{}           // want "combined.Box is missing field Value$"
	_ = Box[chan int]{}       // want "combined.Box is missing field Value$"
	_ = Box[string]{}
	_ = Box[map[string]int]{Value: make(map[string]int)}
}

type Counts map[string]int

type Worker struct {
	ID     int
	Events Counts
	Limit  *int
	Done   chan struct{}
}

func checkCombinedKinds() {
	_ = Worker{} // want "combined.Worker is missing fields Events, Limit, Done$"
	_ = Worker{Events: make(Counts), Limit: new(int), Done: make(chan struct{})}
}
