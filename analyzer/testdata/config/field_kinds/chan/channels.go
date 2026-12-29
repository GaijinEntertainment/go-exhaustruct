package channels

type Worker struct {
	Input  <-chan int
	Output chan<- int
	Done   chan struct{}
	ID     *int
}

func shouldFailMissingChannelBeforeReceive() int {
	w := Worker{Output: make(chan int), Done: make(chan struct{})} // want "channels.Worker is missing field Input$"
	return <-w.Input
}

func shouldFailMissingChannelBeforeSend() {
	w := Worker{Input: make(chan int), Done: make(chan struct{})} // want "channels.Worker is missing field Output$"
	w.Output <- 1
}

func shouldFailMissingChannelBeforeClose() {
	w := Worker{Input: make(chan int), Output: make(chan int)} // want "channels.Worker is missing field Done$"
	close(w.Done)
}

func shouldPassWithAllChannelsInitialized() {
	w := Worker{Input: make(chan int), Output: make(chan int), Done: make(chan struct{})}
	close(w.Done)
}
