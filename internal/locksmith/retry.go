package locksmith

import (
	"errors"
	"time"
)

// Retry executes a function multiple times until it succeeds or the maximum attempts are reached.
//
// Usage Example:
//
//	result, err := Retry(3, time.Second, func() (int, error) {
//	    if rand.Intn(2) == 0 {
//	        return 0, errors.New("random failure")
//	    }
//	    return 42, nil
//	})
//	// If successful, result == 42, else err is returned
func Retry[T any](attempts int, delay time.Duration, fn func() (T, error)) (T, error) {
	var result T
	var err error
	for i := 0; i < attempts; i++ {
		if result, err = fn(); err == nil {
			return result, nil
		}
		time.Sleep(delay)
	}
	return result, errors.New("max retry attempts reached")
}
