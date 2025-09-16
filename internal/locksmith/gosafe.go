package locksmith

import "log"

// GoSafe starts a goroutine and recovers from panics, logging any errors.
//
// Usage Example:
//
//	GoSafe(func() {
//	    panic("something went wrong") // Won't crash the app
//	})
func GoSafe2(fn func()) {
	go func() {
		defer func() {
			if r := recover(); r != nil {
				log.Printf("Recovered from panic: %v", r)
			}
		}()

		fn()
	}()
}

func GoSafe(fn func(), onPanic func(any)) {
	go func() {
		defer func() {
			if r := recover(); r != nil {
				onPanic(r)
			}
		}()

		fn()
	}()
}
