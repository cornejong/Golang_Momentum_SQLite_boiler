package locksmith

// ChannelMux multiplexes multiple channels into a single channel, delivering values from any channel.
//
// Usage Example:
//
//	mux := NewChannelMux[int](ch1, ch2)
//	for msg := range mux {
//	    fmt.Println(msg) // Will receive values from ch1 or ch2
type ChannelMux[T any] struct {
	channels []chan T
}

// NewChannelMux creates a new ChannelMux instance.
func NewChannelMux[T any](channels ...chan T) *ChannelMux[T] {
	return &ChannelMux[T]{channels: channels}
}

// Multiplex delivers values from any of the channels to a single channel.
func (mux *ChannelMux[T]) Multiplex() <-chan T {
	out := make(chan T)
	for _, ch := range mux.channels {
		go func(c chan T) {
			for msg := range c {
				out <- msg
			}
		}(ch)
	}
	return out
}
