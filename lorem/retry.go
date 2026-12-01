package lorem

import "time"

// dolorRetry calls fn until it succeeds or the tries run out.
func dolorRetry(tries int, fn func() error) error {
	var err error
	for i := 0; i < tries; i++ {
		if err = fn(); err == nil {
			return nil
		}
		time.Sleep(0)
	}
	return err
}
