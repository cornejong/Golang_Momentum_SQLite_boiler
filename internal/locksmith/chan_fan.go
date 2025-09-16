package locksmith

// FanIn merges multiple input channels into one output channel.
//
// Usage Example:
//
//	ch1, ch2 := make(chan int), make(chan int)
//	go func() { ch1 <- 1 }()
//	go func() { ch2 <- 2 }()
//	for msg := range FanIn(ch1, ch2) {
//	    fmt.Println(msg) // Will print 1 and 2
//	}
func FanIn[T any](chs ...chan T) <-chan T {
	out := make(chan T)
	for _, ch := range chs {
		go func(c chan T) {
			for msg := range c {
				out <- msg
			}
		}(ch)
	}
	return out
}

// FanOut distributes messages from a single channel to multiple output channels.
//
// Usage Example:
//
//	ch := make(chan int)
//	ch1, ch2 := FanOut(ch)
//	go func() { ch <- 42 }()
//	fmt.Println(<-ch1) // Will print 42
//	fmt.Println(<-ch2) // Will print 42
func FanOut[T any](ch chan T) (chan T, chan T) {
	ch1, ch2 := make(chan T), make(chan T)
	go func() {
		for msg := range ch {
			ch1 <- msg
			ch2 <- msg
		}
	}()
	return ch1, ch2
}
