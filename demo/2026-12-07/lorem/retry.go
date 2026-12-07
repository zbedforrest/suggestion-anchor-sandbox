package lorem

import "time"

// Retrier decides how long to wait between attempts.
type Retrier struct {
	Max  int
	Base time.Duration
}

// Wait returns the pause before retry number attempt and whether a retry is allowed.
func (r Retrier) Wait(attempt int) (time.Duration, bool) {
	if attempt >= r.Max {
		return 0, false
	}
	if attempt == 0 {
		return 0, true
	}
	return r.Base << attempt, true
}

// Do calls fn until it succeeds or the retries run out.
func (r Retrier) Do(fn func() error) error {
	for attempt := 0; ; attempt++ {
		err := fn()
		if err == nil {
			return nil
		}
		pause, ok := r.Wait(attempt)
		if !ok {
			return err
		}
		time.Sleep(pause)
	}
}
